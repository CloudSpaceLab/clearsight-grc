use std::{env, fs, path::PathBuf};

fn main() {
    let frontend = PathBuf::from(env::var_os("CARGO_MANIFEST_DIR").unwrap())
        .join("../frontend")
        .canonicalize()
        .expect("Find the frontend source directory");
    let manifest = "public-demo-files.txt";
    println!("cargo:rerun-if-changed={manifest}");
    let mut routes = String::from("&[\n");
    for file in fs::read_to_string(manifest).unwrap().lines() {
        let asset = file.strip_prefix("assets/");
        let basename = asset.unwrap_or(file);
        assert!(
            basename.bytes().all(|byte| byte.is_ascii_alphanumeric()
                || matches!(byte, b'.' | b'-' | b'_'))
        );
        let content_type = match (asset, basename.rsplit_once('.').map(|(_, ext)| ext)) {
            (None, Some("html")) => "text/html; charset=utf-8",
            (Some(_), Some("css")) => "text/css; charset=utf-8",
            (Some(_), Some("js" | "mjs")) => "text/javascript; charset=utf-8",
            (Some(_), Some("json")) => "application/json",
            _ => panic!("Unsupported public file {file}"),
        };
        let path = frontend.join(file);
        assert!(path.is_file() && !path.is_symlink());
        assert_eq!(
            path.canonicalize().unwrap(),
            path,
            "Public file must be inside the frontend tree"
        );
        println!("cargo:rerun-if-changed={}", path.display());
        routes.push_str(&format!(
            "    (\"/{file}\", {content_type:?}, include_bytes!({path:?})),\n"
        ));
    }
    routes.push_str("]\n");
    let output = PathBuf::from(env::var_os("OUT_DIR").unwrap()).join("frontend.rs");
    fs::write(output, routes).unwrap();
}
