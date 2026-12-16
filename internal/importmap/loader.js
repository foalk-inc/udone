// udone's CommonJS loader, which `config` precedes: the package prefix, the
// integrity of each CommonJS file, the NODE_ENV the packages see, where each
// require in it leads, and the URL of each CommonJS file that runs as an ES
// module of its own, which exports its run function as r.

// Packages read NODE_ENV to turn on their development checks. They get it as
// an argument, so the page needs no global process.
const process = { env: { NODE_ENV: config.nodeEnv } };

const loading = new Map(); // file → promise of its code, or of its namespace
const codes = new Map(); // CommonJS file → function running its code
const namespaces = new Map(); // ES module file → namespace
const modules = new Map(); // CommonJS file → module, once it runs
const runs = new Map(); // CommonJS file of config.modules → its run function

function fetchFile(file) {
  if (!loading.has(file)) {
    const url = config.prefix + file;
    loading.set(
      file,
      file in config.modules
        ? import(config.modules[file]).then((namespace) => runs.set(file, namespace.r))
        : file in config.requires
        ? fetch(url, { integrity: config.integrity[file] }).then(async (response) => {
            if (!response.ok) throw new Error(`${url}: ${response.status}`);
            codes.set(file, await compile(new URL(url, location.href).href, await response.text()));
          })
        : file.endsWith(".json")
          ? fetch(url, { integrity: config.integrity[file] }).then(async (response) => {
              if (!response.ok) throw new Error(`${url}: ${response.status}`);
              namespaces.set(file, await response.json());
            })
          : import(url).then((namespace) => namespaces.set(file, namespace)),
    );
  }
  return loading.get(file);
}

// compile makes a function of a CommonJS file's source, the file at url,
// which takes module, exports, require and process, as Node's wrapper does.
// It runs the source as a classic script from a blob: URL, so that a page's
// Content Security Policy needs blob: in script-src, not unsafe-eval; a
// module would do, but a module is always strict, and some files are not.
// The script hands the function to the loader through its own element, so
// the page gets no global. The first line of the source stays on the
// script's first line, keeping line numbers.
function compile(url, source) {
  const blob = URL.createObjectURL(
    new Blob(
      [`document.currentScript.udone(function (module, exports, require, process) {${source}\n});\n//# sourceURL=${url}`],
      { type: "text/javascript" },
    ),
  );
  return new Promise((resolve, reject) => {
    const script = document.createElement("script");
    let code;
    script.udone = (f) => (code = f);
    script.src = blob;
    script.onload = script.onerror = (event) => {
      URL.revokeObjectURL(blob);
      script.remove();
      if (code) resolve(code);
      else if (event.type === "error")
        reject(new Error(`${url} did not run: a Content Security Policy must allow blob: in script-src`));
      else reject(new Error(`${url} did not run: see the error before this one`));
    };
    document.head.append(script);
  });
}

// Every file file can require, itself included: require is synchronous, so all
// of them must be here before it runs. A file of config.modules imports what
// it requires itself.
function reachable(file) {
  const seen = new Set([file]);
  const stack = [file];
  while (stack.length > 0) {
    const f = stack.pop();
    if (f in config.modules) continue;
    for (const target of Object.values(config.requires[f] ?? {})) {
      if (!seen.has(target)) {
        seen.add(target);
        stack.push(target);
      }
    }
  }
  return seen;
}

function run(file) {
  if (namespaces.has(file)) return namespaces.get(file);
  if (runs.has(file)) return runs.get(file)();
  let module = modules.get(file);
  if (module) return module.exports;
  module = { exports: {} };
  modules.set(file, module); // before running, for require cycles
  const require = (specifier) => {
    const target = config.requires[file][specifier];
    if (target === undefined) {
      const error = new Error(`Cannot find module '${specifier}' from ${file}`);
      error.code = "MODULE_NOT_FOUND";
      throw error;
    }
    return run(target);
  };
  codes.get(file).call(module.exports, module, module.exports, require, process);
  return module.exports;
}

// load fetches file and everything it requires, then runs it.
export async function load(file) {
  await Promise.all([...reachable(file)].map(fetchFile));
  return run(file);
}
