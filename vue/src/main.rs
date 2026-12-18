//! PROTOTYPE: Vue single-file components, compiled by vize, behind the same
//! stdin/stdout protocol as udone-solid's serve:
//!
//!   udone-vue serve
//!
//! request  "<filename>\t<len>[\tproduction]\n<source>"
//! response "<ok|err>\t<len>\n<body>"
//!
//! filename is the file's path relative to the app, as src/App.vue: the scope
//! id of its scoped styles, and its hot module id, are a hash of it, as with
//! @vitejs/plugin-vue. The body is a module: TypeScript may remain, which the
//! host strips. Its styles are added to the page by the module itself.

use std::io::{self, BufRead, Read, Write};

use vize_atelier_sfc::{
    SfcCompileOptions, SfcParseOptions, compile_sfc_for_embedding, generate_bundler_scope_id,
    parse_sfc,
};

/// What this compiler does not handle yet, said rather than compiled wrong.
fn unsupported(descriptor: &vize_atelier_sfc::types::SfcDescriptor<'_>) -> Option<String> {
    for style in &descriptor.styles {
        if let Some(lang) = style.lang.as_deref()
            && lang != "css"
        {
            return Some(format!(
                "<style lang=\"{lang}\"> is not supported by udone's Vue plugin yet: write plain CSS"
            ));
        }
        if style.module.is_some() {
            return Some(
                "<style module> is not supported by udone's Vue plugin yet: use <style scoped>"
                    .into(),
            );
        }
        if style.src.is_some() {
            return Some("<style src> is not supported by udone's Vue plugin yet".into());
        }
    }
    for script in [&descriptor.script, &descriptor.script_setup]
        .into_iter()
        .flatten()
    {
        if script.attrs.contains_key("vapor") {
            return Some(
                "<script vapor> is not supported: Vapor mode needs a Vue runtime udone does not set up"
                    .into(),
            );
        }
        if script.src.is_some() {
            return Some("<script src> is not supported by udone's Vue plugin yet".into());
        }
        if let Some(lang) = script.lang.as_deref()
            && !matches!(lang, "ts" | "js")
        {
            return Some(format!(
                "<script lang=\"{lang}\"> is not supported by udone's Vue plugin yet: use ts or js"
            ));
        }
    }
    None
}

fn transform(filename: &str, source: &str, production: bool) -> Result<String, String> {
    let parse = SfcParseOptions {
        filename: filename.into(),
        ..SfcParseOptions::default()
    };
    let descriptor = parse_sfc(source, parse).map_err(|e| e.message.to_string())?;
    if let Some(message) = unsupported(&descriptor) {
        return Err(message);
    }
    // The hash of the path alone: it stays as the file is edited, so a hot
    // update finds the components of the last version.
    let id = generate_bundler_scope_id(filename, None, false, None);
    let mut options = SfcCompileOptions::default();
    options.parse.filename = filename.into();
    // Not script.inline_template: that is the standalone output for a global
    // Vue, which the page has not.
    options.template.is_prod = production;
    options.scope_id = Some(id.clone());
    let result = compile_sfc_for_embedding(&descriptor, options).map_err(|e| e.message.to_string())?;
    if let Some(error) = result.errors.first() {
        return Err(error.message.to_string());
    }
    if !result.exports_component {
        return Err("the component could not be made the module's default export".into());
    }
    let mut code = result.code.to_string();
    if let Some(css) = result.css.as_deref().filter(|css| !css.trim().is_empty()) {
        code.push_str(&style_code(&id, css));
    }
    if !production && code.contains("\nexport default _sfc_main;") {
        code.push_str(&hot_code(&id));
    }
    Ok(code)
}

/// style_code adds css to the page in a style element of its own, which the
/// next version of the module replaces.
fn style_code(id: &str, css: &str) -> String {
    let css = serde_json::to_string(css).expect("a string serializes");
    format!(
        r#"
if (typeof document !== "undefined") {{
  let style = document.querySelector('style[data-vue-id="{id}"]');
  if (!style) {{
    style = document.createElement("style");
    style.setAttribute("data-vue-id", "{id}");
    document.head.append(style);
  }}
  style.textContent = {css};
}}
"#
    )
}

/// hot_code has Vue's own hot runtime, in its development build, swap the
/// component in place: its mounted instances take the next version, with
/// their state reset.
fn hot_code(id: &str) -> String {
    format!(
        r#"
_sfc_main.__hmrId = "{id}";
if (import.meta.hot && typeof __VUE_HMR_RUNTIME__ !== "undefined") {{
  __VUE_HMR_RUNTIME__.createRecord("{id}", _sfc_main);
  import.meta.hot.accept((next) => {{
    if (next?.default) __VUE_HMR_RUNTIME__.reload("{id}", next.default);
  }});
}}
"#
    )
}

/// Splits `<filename>\t<len>[\tproduction]`.
fn parse_header(header: &str) -> Option<(&str, usize, bool)> {
    let mut fields = header.split('\t');
    let filename = fields.next()?;
    let len = fields.next()?.parse().ok()?;
    let production = match fields.next() {
        None => false,
        Some("production") => true,
        Some(_) => return None,
    };
    fields
        .next()
        .is_none()
        .then_some((filename, len, production))
}

fn main() -> io::Result<()> {
    let args: Vec<String> = std::env::args().skip(1).collect();
    if args.as_slice() != ["serve"] {
        eprintln!("usage: udone-vue serve");
        std::process::exit(2);
    }
    let mut input = io::stdin().lock();
    let mut output = io::stdout().lock();
    let mut header = String::new();
    while input.read_line(&mut header)? > 0 {
        let (filename, len, production) = parse_header(header.trim_end())
            .ok_or_else(|| io::Error::other("bad request header"))?;
        let mut source = vec![0; len];
        input.read_exact(&mut source)?;
        let (status, body) = match String::from_utf8(source) {
            Ok(source) => match transform(filename, &source, production) {
                Ok(code) => ("ok", code),
                Err(message) => ("err", format!("{filename}: {message}")),
            },
            Err(e) => ("err", format!("invalid UTF-8: {e}")),
        };
        write!(output, "{status}\t{}\n{body}", body.len())?;
        output.flush()?;
        header.clear();
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::transform;

    #[test]
    fn compiles_script_setup_with_scoped_style() {
        let source = r#"<script setup lang="ts">
import { ref } from "vue";
const count = ref<number>(0);
</script>
<template><button @click="count++">{{ count }}</button></template>
<style scoped>button { color: red; }</style>
"#;
        let code = transform("src/A.vue", source, false).unwrap();
        assert!(code.contains("export default _sfc_main;"), "{code}");
        assert!(code.contains("__scopeId"), "{code}");
        assert!(code.contains("data-vue-id"), "{code}");
        assert!(code.contains("__VUE_HMR_RUNTIME__"), "{code}");
    }

    #[test]
    fn rejects_what_it_does_not_support() {
        for source in [
            "<template><p/></template><style lang=\"scss\">p{}</style>",
            "<template><p/></template><style module>p{}</style>",
            "<script setup vapor>const a = 1</script><template><p/></template>",
        ] {
            assert!(transform("src/A.vue", source, false).is_err(), "{source}");
        }
    }
}
