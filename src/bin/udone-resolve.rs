//! The resolver of udone-solid alone (an experiment: how small and quick a
//! module without the Solid compiler is).
//!
//!   udone-resolve resolve   as udone-solid resolve

#[path = "../resolve.rs"]
mod resolve;

use std::io::{self, Read, Write};

fn main() -> io::Result<()> {
    let mut request = String::new();
    io::stdin().read_to_string(&mut request)?;
    let response = resolve::resolve(&request).map_err(io::Error::other)?;
    io::stdout().write_all(response.as_bytes())
}
