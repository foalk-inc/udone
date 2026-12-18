// usage: vizewasi <file.vue> <dev|prod|ssr> [map]
// prints one JSON object on stdout.
use vize_atelier_core::{CodegenOptions, TemplateSyntaxMode};
use vize_atelier_sfc::{
    SfcCompileOptions, SfcParseOptions, compile_sfc_for_embedding, parse_sfc,
    compile_sfc_with_template_syntax_and_codegen_options,
};

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let path = &args[1];
    let mode = args.get(2).map(String::as_str).unwrap_or("dev");
    let map = args.get(3).map(String::as_str) == Some("map");
    let src = std::fs::read_to_string(path).unwrap();
    let name = if args.get(3).map(String::as_str) == Some("full") { path.clone() } else { std::path::Path::new(path).file_name().unwrap().to_string_lossy().to_string() };
    let mut po = SfcParseOptions::default();
    po.filename = name.as_str().into();
    let d = match parse_sfc(&src, po) {
        Ok(d) => d,
        Err(e) => {
            println!("{}", serde_json::json!({"fatal": format!("parse: {:?}", e)}));
            return;
        }
    };
    let mut o = SfcCompileOptions::default();
    o.parse.filename = name.as_str().into();
    o.script.is_ts = false;
    o.template.is_ts = false;
    if mode == "prod" || mode == "ssr" {
        o.template.is_prod = true;
    }
    if mode == "ssr" {
        o.template.ssr = true;
    }
    if std::env::var("RAW").is_ok() || args.get(3).map(String::as_str) == Some("raw") {
        match vize_atelier_sfc::compile_sfc(&d, o) { Ok(r) => println!("{}", r.code), Err(e) => println!("ERR {:?}", e) }
        return;
    }
    if map {
        let mut c = CodegenOptions::default();
        c.source_map = true;
        match compile_sfc_with_template_syntax_and_codegen_options(&d, o, TemplateSyntaxMode::Standard, c) {
            Ok(r) => println!("{}", serde_json::json!({"code": r.code.to_string(), "map": r.map})),
            Err(e) => println!("{}", serde_json::json!({"fatal": format!("{:?}", e)})),
        }
        return;
    }
    match compile_sfc_for_embedding(&d, o) {
        Ok(r) => println!(
            "{}",
            serde_json::json!({
                "code": r.code.to_string(),
                "css": r.css.map(|c| c.to_string()),
                "errors": r.errors.iter().map(|e| format!("{:?}", e)).collect::<Vec<_>>(),
                "warnings": r.warnings.iter().map(|e| format!("{:?}", e)).collect::<Vec<_>>(),
                "scopeId": r.scope_id.map(|s| s.to_string()),
                "exportsComponent": r.exports_component,
            })
        ),
        Err(e) => println!("{}", serde_json::json!({"fatal": format!("{:?}", e)})),
    }
}
