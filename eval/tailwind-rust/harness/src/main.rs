//! Times wind as a library: one scan of the app, one parse of the sheet, then
//! repeated generation, as a dev server would rebuild after an edit.
//! usage: harness <src dir> <tailwindcss theme.css>

use std::{env, fs, path::Path, time::Instant};

fn ms(d: std::time::Duration) -> f64 {
    d.as_secs_f64() * 1000.0
}

fn main() {
    let args: Vec<String> = env::args().collect();
    let t = Instant::now();
    let candidates = reperfect_wind::scan_dir(Path::new(&args[1])).expect("scan");
    let scan = t.elapsed();
    let theme = fs::read_to_string(&args[2]).expect("theme.css");
    for (name, sheet) in [
        ("package theme + @tailwind utilities", format!("{theme}\n@tailwind utilities;\n")),
        ("@import \"wind\"", "@import \"wind\";\n".to_string()),
    ] {
        let t = Instant::now();
        let compiler = match reperfect_wind::Compiler::from_stylesheet(&sheet) {
            Ok(c) => c,
            Err(e) => {
                println!("{name}: parse failed: {e:?}");
                continue;
            }
        };
        let parse = t.elapsed();
        let mut times = Vec::new();
        let mut bytes = 0;
        let mut failed = None;
        for _ in 0..20 {
            let t = Instant::now();
            match compiler.generate(&candidates) {
                Ok(css) => bytes = css.len(),
                Err(e) => {
                    failed = Some(format!("{e:?}"));
                    break;
                }
            }
            times.push(t.elapsed());
        }
        if let Some(e) = failed {
            println!("{name}: generate failed: {e}");
            continue;
        }
        times.sort();
        println!(
            "{name}: {} candidates; scan {:.1} ms, parse {:.1} ms, generate median {:.1} ms; {} bytes",
            candidates.len(),
            ms(scan),
            ms(parse),
            ms(times[times.len() / 2]),
            bytes
        );
    }
}
