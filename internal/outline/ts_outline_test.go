package outline

import (
	"strings"
	"testing"
)

func TestTSOutline(t *testing.T) {
	src := `import { Request, Response } from 'express';
import { Logger } from './logger';

export interface Config {
    host: string;
    port: number;
}

export type Handler = (req: Request, res: Response) => void;

export class Server {
    private config: Config;

    constructor(config: Config) {
        this.config = config;
    }

    start(): void {
        console.log("starting");
    }
}

export function createApp(config: Config): Server {
    return new Server(config);
}

export const DEFAULT_PORT = 8080;

export const handleHealth = (req: Request, res: Response) => {
    res.json({ status: 'ok' });
};
`
	result := Generate("server.ts", src)

	checks := []string{"Config", "Handler", "Server", "createApp", "DEFAULT_PORT", "handleHealth"}
	for _, c := range checks {
		if !strings.Contains(result, c) {
			t.Errorf("should contain %q, got:\n%s", c, result)
		}
	}
}
