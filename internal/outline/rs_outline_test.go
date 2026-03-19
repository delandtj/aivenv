package outline

import (
	"strings"
	"testing"
)

func TestRustOutline(t *testing.T) {
	src := `use std::io;
use std::collections::HashMap;

pub struct Config {
    host: String,
    port: u16,
}

pub enum Command {
    Start,
    Stop,
    Reload,
}

pub trait Handler {
    fn handle(&self, cmd: Command);
}

impl Config {
    pub fn new(host: String, port: u16) -> Self {
        Config { host, port }
    }

    pub fn from_env() -> Self {
        Config::new("localhost".to_string(), 8080)
    }
}

pub fn main() {
    let config = Config::from_env();
    println!("Starting on {}:{}", config.host, config.port);
}
`
	result := Generate("main.rs", src)

	checks := []string{"Config", "Command", "Handler", "main", "struct", "enum", "trait", "impl"}
	for _, c := range checks {
		if !strings.Contains(result, c) {
			t.Errorf("should contain %q, got:\n%s", c, result)
		}
	}
}
