export PATH=$PATH:/usr/local/go/bin

cargo build --manifest-path rust_core/Cargo.toml --release
go build
