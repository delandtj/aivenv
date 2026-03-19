package outline

import (
	"strings"
	"testing"
)

func TestPythonOutline(t *testing.T) {
	src := `import os
from typing import Optional

class Server:
    def __init__(self, host: str, port: int):
        self.host = host
        self.port = port

    def start(self):
        pass

    def stop(self):
        pass

def create_app(config: dict) -> Server:
    return Server(config["host"], config["port"])

def main():
    app = create_app({"host": "localhost", "port": 8080})
    app.start()
`
	result := Generate("server.py", src)

	checks := []string{"Server", "__init__", "start", "stop", "create_app", "main"}
	for _, c := range checks {
		if !strings.Contains(result, c) {
			t.Errorf("should contain %q, got:\n%s", c, result)
		}
	}
}
