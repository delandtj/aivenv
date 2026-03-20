package semantic

import (
	"strings"
	"testing"
)

func TestCompressDockerBuild(t *testing.T) {
	input := `Step 1/6 : FROM golang:1.21-alpine
 ---> abc123
Step 2/6 : WORKDIR /app
 ---> Using cache
 ---> def456
Step 3/6 : COPY . .
 ---> ghi789
Step 4/6 : RUN go build -o /app/server
 ---> jkl012
Step 5/6 : EXPOSE 8080
 ---> mno345
Removing intermediate container pqr678
Step 6/6 : CMD ["server"]
 ---> stu901
Successfully built stu901
`
	got := Compress("docker", input, 0)
	if !strings.Contains(got, "Step") {
		t.Errorf("should contain step summaries, got:\n%s", got)
	}
	if strings.Contains(got, "--->") {
		t.Errorf("should strip layer hashes, got:\n%s", got)
	}
}

func TestCompressDockerPull(t *testing.T) {
	input := `abc123: Pull complete
def456: Pull complete
ghi789: Pull complete
jkl012: Already exists
mno345: Already exists
Digest: sha256:abc123def456
Status: Downloaded newer image for golang:1.21
`
	got := Compress("docker", input, 0)
	if !strings.Contains(got, "pulled") {
		t.Errorf("should summarize pulls, got:\n%s", got)
	}
	if !strings.Contains(got, "cached") {
		t.Errorf("should summarize cached layers, got:\n%s", got)
	}
}

func TestCompressDockerError(t *testing.T) {
	input := `Error response from daemon: No such container: myapp
`
	got := Compress("docker", input, 1)
	if !strings.Contains(got, "Error") {
		t.Errorf("should preserve error on failure, got:\n%s", got)
	}
}
