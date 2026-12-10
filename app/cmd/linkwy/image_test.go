//go:build imagecheck

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/migrate/migrations"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

// imageFixture owns one disposable Compose project. Nothing is pulled or shared with an installation.
type imageFixture struct {
	t                                              *testing.T
	image, platform, project, file, override, port string
	env                                            []string
}

func imageCommand(t *testing.T, env []string, args ...string) ([]byte, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Env = append(os.Environ(), env...)
	return cmd.CombinedOutput()
}

func imageDocker(t *testing.T, args ...string) string {
	t.Helper()
	out, err := imageCommand(t, nil, args...)
	require.NoError(t, err, "docker %v: %s", args, out)
	return strings.TrimSpace(string(out))
}

func newImageFixture(t *testing.T) *imageFixture {
	t.Helper()
	ref := os.Getenv("LINKWY_TEST_IMAGE")
	require.NotEmpty(t, ref, "run make image-check with a locally built release image")
	platform := imageDocker(t, "image", "inspect", "--format", "{{.Os}}/{{.Architecture}}", ref)
	if want := os.Getenv("LINKWY_TEST_PLATFORM"); want != "" {
		require.Equal(t, want, platform)
	}
	file, err := filepath.Abs("../../../docker-compose.yml")
	require.NoError(t, err)
	dir := t.TempDir()
	f := &imageFixture{t: t, image: ref, platform: platform, project: fmt.Sprintf("linkwy-imagecheck-%d", time.Now().UnixNano()), file: file, override: filepath.Join(dir, "override.yml")}
	f.env = []string{"LINKWY_IMAGE_DIGEST=" + strings.Repeat("a", 64), "LINKWY_HOST_PORT=0", "LW_HTTP_PORT=18080", "LW_BACKUP_DIR=", "LW_LOG_LEVEL=info", "COMPOSE_ENV_FILES=", "COMPOSE_DISABLE_ENV_FILE=1"}
	f.writeOverride("")
	t.Cleanup(func() {
		out, err := imageCommand(t, f.env, f.args("down", "--volumes", "--remove-orphans", "--timeout", "15")...)
		if err != nil {
			t.Errorf("Table 7 project cleanup: %v: %s", err, out)
		}
	})
	t.Logf("Table 7: %s %s project=%s", platform, ref, f.project)
	return f
}

func (f *imageFixture) writeOverride(extra string) {
	f.t.Helper()
	require.NoError(f.t, os.WriteFile(f.override, []byte("services:\n  linkwy:\n    image: "+f.image+"\n    platform: "+f.platform+"\n    pull_policy: never\n    restart: 'no'\n"+extra), 0600))
}

func (f *imageFixture) args(args ...string) []string {
	return append([]string{"compose", "--env-file", "/dev/null", "--project-name", f.project, "--file", f.file, "--file", f.override}, args...)
}

func (f *imageFixture) compose(args ...string) string {
	f.t.Helper()
	out, err := imageCommand(f.t, f.env, f.args(args...)...)
	if err != nil {
		logs, _ := imageCommand(f.t, f.env, f.args("logs", "--no-color")...)
		f.t.Logf("Table 7 container logs: %s", logs)
	}
	require.NoError(f.t, err, "Table 7 compose %v: %s", args, out)
	return strings.TrimSpace(string(out))
}

func (f *imageFixture) id() string { return f.compose("ps", "--all", "--quiet", "linkwy") }

func (f *imageFixture) start() {
	f.t.Helper()
	f.compose("up", "--detach", "--pull", "never", "--wait", "--wait-timeout", "75")
	host, port, err := net.SplitHostPort(f.compose("port", "linkwy", "18080"))
	require.NoError(f.t, err)
	require.Equal(f.t, "127.0.0.1", host)
	assigned, err := strconv.Atoi(port)
	require.NoError(f.t, err)
	require.Positive(f.t, assigned)
	f.port = port
}

func (f *imageFixture) get(path string) (int, string) {
	f.t.Helper()
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Get("http://127.0.0.1:" + f.port + path)
	require.NoError(f.t, err)
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	require.NoError(f.t, err)
	return response.StatusCode, string(body)
}

func TestServerImageCompose(t *testing.T) {
	f := newImageFixture(t)
	args := []string{"compose", "--env-file", "/dev/null", "-f", f.file, "config", "--images"}
	base, err := imageCommand(t, f.env, args...)
	require.NoError(t, err)
	require.Equal(t, "ghcr.io/wojtek534/linkwy@sha256:"+strings.Repeat("a", 64), strings.TrimSpace(string(base)))
	empty, err := imageCommand(t, append(append([]string{}, f.env...), "LINKWY_IMAGE_DIGEST="), args...)
	require.Error(t, err)
	require.Contains(t, string(empty), "LINKWY_IMAGE_DIGEST")
	var resolved struct {
		Services map[string]struct {
			Image    string
			ReadOnly bool    `json:"read_only"`
			CPUs     float64 `json:"cpus"`
			Memory   string  `json:"mem_limit"`
			Ports    []struct {
				HostIP    string `json:"host_ip"`
				Target    int
				Published string
			}
			Volumes []struct {
				Type, Source, Target string
				ReadOnly             bool `json:"read_only"`
			}
		}
	}
	require.NoError(t, json.Unmarshal([]byte(f.compose("config", "--format", "json")), &resolved))
	require.Len(t, resolved.Services, 1, "only Linkwy is active")
	service := resolved.Services["linkwy"]
	require.Equal(t, f.image, service.Image)
	require.True(t, service.ReadOnly)
	require.Positive(t, service.CPUs)
	require.NotEmpty(t, service.Memory)
	require.Len(t, service.Ports, 1)
	require.Equal(t, "127.0.0.1", service.Ports[0].HostIP)
	require.Equal(t, "0", service.Ports[0].Published)
	require.Equal(t, 18080, service.Ports[0].Target)
	require.Len(t, service.Volumes, 1)
	require.Equal(t, "volume", service.Volumes[0].Type)
	require.Equal(t, "/data", service.Volumes[0].Target)
	require.False(t, service.Volumes[0].ReadOnly)
	f.start()
	require.Len(t, strings.Fields(f.compose("ps", "--quiet")), 1)
	id := f.id()
	require.Equal(t, "127.0.0.1:"+f.port, imageDocker(t, "inspect", "--format", `{{with index .NetworkSettings.Ports "18080/tcp"}}{{(index . 0).HostIp}}:{{(index . 0).HostPort}}{{end}}`, id))
	require.Contains(t, imageDocker(t, "inspect", "--format", "{{json .Mounts}}", id), `"RW":true`)
	require.Contains(t, imageDocker(t, "exec", id, "/linkwy", "backup", "/data/writable-check.db"), "the database is copied")
	testLitestreamExample(t, f)
}

func TestServerImageRuntime(t *testing.T) {
	f := newImageFixture(t)
	revision := os.Getenv("LINKWY_TEST_REVISION")
	require.NotEmpty(t, revision)
	checks := []struct{ name, format, want string }{
		{"revision", "{{index .Config.Labels \"org.opencontainers.image.revision\"}}", revision},
		{"identity", "{{.Config.User}}", "65532:65532"},
		{"entrypoint", "{{json .Config.Entrypoint}}", `["/linkwy"]`},
		{"command", "{{json .Config.Cmd}}", `["serve"]`},
		{"health", "{{json .Config.Healthcheck.Test}}", `["CMD","/linkwy","health"]`},
	}
	for _, tt := range checks {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, imageDocker(t, "image", "inspect", "--format", tt.format, f.image))
		})
	}
	f.start()
	id := f.id()
	for _, tt := range []struct{ format, want string }{
		{"{{.HostConfig.ReadonlyRootfs}}", "true"},
		{"{{json .HostConfig.CapDrop}}", `["ALL"]`},
		{"{{json .HostConfig.SecurityOpt}}", `["no-new-privileges:true"]`},
		{"{{.HostConfig.Privileged}}", "false"},
		{"{{.HostConfig.NanoCpus}}", "1000000000"},
		{"{{.HostConfig.Memory}}", "536870912"},
	} {
		require.Equal(t, tt.want, imageDocker(t, "inspect", "--format", tt.format, id))
	}
	imageDocker(t, "exec", id, "/linkwy", "health")
	out, err := imageCommand(t, nil, "exec", "--env", "LW_HTTP_PORT=1", id, "/linkwy", "health")
	require.Error(t, err, "an absent listener must fail health: %s", out)
	for _, shell := range []string{"/bin/sh", "/bin/bash", "/busybox/sh"} {
		out, err := imageCommand(t, nil, "exec", id, shell, "-c", "exit 0")
		require.Error(t, err, "shell %s must be absent: %s", shell, out)
	}
	f.compose("stop", "--timeout", "15")
	require.Equal(t, "0", imageDocker(t, "inspect", "--format", "{{.State.ExitCode}}", id))
}

// engineRequest reaches the selected Docker context through its CLI, including SSH contexts.
// A TTY on the engine side exercises the supported private admin prompts without a host terminal.
func engineRequest(t *testing.T, path string, body any) (*bufio.Reader, io.WriteCloser, func()) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	cmd := exec.CommandContext(ctx, "docker", "system", "dial-stdio")
	input, err := cmd.StdinPipe()
	require.NoError(t, err)
	output, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	finish := func() { _ = input.Close(); cancel(); _ = cmd.Wait() }
	t.Cleanup(finish)
	data, err := json.Marshal(body)
	require.NoError(t, err)
	request, err := http.NewRequest(http.MethodPost, "http://docker"+path, bytes.NewReader(data))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Connection", "Upgrade")
	request.Header.Set("Upgrade", "tcp")
	require.NoError(t, request.Write(input))
	reader := bufio.NewReader(output)
	response, err := http.ReadResponse(reader, request)
	require.NoError(t, err)
	require.Contains(t, []int{http.StatusOK, http.StatusCreated, http.StatusSwitchingProtocols}, response.StatusCode)
	if response.StatusCode != http.StatusSwitchingProtocols {
		result, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		return bufio.NewReader(bytes.NewReader(result)), input, finish
	}
	return reader, input, finish
}

type adminAnswer struct{ prompt, answer string }

const originalFixturePassword = "Invented test password 9472!"

func bootstrapImageAdmin(t *testing.T, id string) {
	t.Helper()
	runImageAdmin(t, id, []adminAnswer{
		{"Name: ", "Image fixture admin"}, {"Email: ", "image-fixture@example.invalid"},
		{"New password (at least 15 characters): ", originalFixturePassword},
		{"Confirm password: ", originalFixturePassword},
	}, "Administrator created. First-admin setup is closed.")
}

func runImageAdmin(t *testing.T, id string, prompts []adminAnswer, expected string) {
	t.Helper()
	reader, _, finish := engineRequest(t, "/containers/"+id+"/exec", map[string]any{"AttachStdin": true, "AttachStdout": true, "AttachStderr": true, "Tty": true, "Cmd": []string{"/linkwy", "admin"}})
	var created struct{ ID string }
	require.NoError(t, json.NewDecoder(reader).Decode(&created))
	finish()
	require.NotEmpty(t, created.ID)
	reader, input, finish := engineRequest(t, "/exec/"+created.ID+"/start", map[string]any{"Detach": false, "Tty": true})
	defer finish()
	for _, step := range prompts {
		var text strings.Builder
		for !strings.HasSuffix(text.String(), step.prompt) {
			b, err := reader.ReadByte()
			require.NoError(t, err, "waiting for admin prompt %q: %s", step.prompt, text.String())
			require.Less(t, text.Len(), 8192)
			text.WriteByte(b)
		}
		_, err := io.WriteString(input, step.answer+"\n")
		require.NoError(t, err)
	}
	result, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Contains(t, string(result), expected)
}

func (f *imageFixture) snapshot() string {
	f.t.Helper()
	dir := f.t.TempDir()
	imageDocker(f.t, "cp", f.id()+":/data/.", dir)
	return dir
}

func imageAccountCount(t *testing.T, dir string) int {
	t.Helper()
	db, err := services.OpenDatabase(t.Context(), dir, migrations.Files)
	require.NoError(t, err)
	defer db.Close()
	var count int
	require.NoError(t, db.DB.QueryRowContext(t.Context(), "SELECT count(*) FROM users WHERE email = ?", "image-fixture@example.invalid").Scan(&count))
	return count
}

func assertFixturePassword(t *testing.T, dir, password string) {
	t.Helper()
	db, err := services.OpenDatabase(t.Context(), dir, migrations.Files)
	require.NoError(t, err)
	defer db.Close()
	var encoded string
	require.NoError(t, db.DB.QueryRowContext(t.Context(), "SELECT password FROM users WHERE email = ?", "image-fixture@example.invalid").Scan(&encoded))
	require.True(t, services.MatchesPassword(encoded, password), "database has the expected administrator credential")
}

func TestServerImageVolume(t *testing.T) {
	f := newImageFixture(t)
	// A named destination models an optional backup mount without host permission assumptions.
	f.writeOverride("    volumes:\n      - backups:/backups\nvolumes:\n  backups:\n")
	f.compose("run", "--rm", "--no-deps", "--volume", f.project+"_backups:/data", "linkwy", "version")
	f.start()
	bootstrapImageAdmin(t, f.id())
	f.compose("stop", "--timeout", "15")
	before := f.snapshot()
	require.Equal(t, 1, imageAccountCount(t, before))
	key, err := services.LoadEncryptionKey(before)
	require.NoError(t, err)
	box, err := services.NewSecretBox(key)
	require.NoError(t, err)
	sealed, err := box.Seal("invented fixture service secret")
	require.NoError(t, err)
	f.compose("up", "--detach", "--force-recreate", "--pull", "never", "--wait", "--wait-timeout", "75")
	f.compose("stop", "--timeout", "15")
	after := f.snapshot()
	require.Equal(t, 1, imageAccountCount(t, after))
	afterKey, err := services.LoadEncryptionKey(after)
	require.NoError(t, err)
	require.Equal(t, key, afterKey, "the encryption key must survive recreation")
	afterBox, err := services.NewSecretBox(afterKey)
	require.NoError(t, err)
	secret, err := afterBox.Open(sealed)
	require.NoError(t, err)
	require.Equal(t, "invented fixture service secret", secret)
	f.start()
	imageDocker(t, "exec", f.id(), "/linkwy", "backup", "/backups/fixture.db")
	f.compose("stop", "--timeout", "15")
	assertFixturePassword(t, f.snapshot(), originalFixturePassword)
	f.start()
	const laterPassword = "Changed fixture password 2368!"
	runImageAdmin(t, f.id(), []adminAnswer{
		{"Type password or factor: ", "password"}, {"Administrator email: ", "image-fixture@example.invalid"},
		{"New password (at least 15 characters): ", laterPassword}, {"Confirm password: ", laterPassword},
	}, "Password reset. Existing sessions have ended.")
	f.compose("stop", "--timeout", "15")
	assertFixturePassword(t, f.snapshot(), laterPassword)
	f.compose("run", "--rm", "--no-deps", "linkwy", "restore", "/backups/fixture.db")
	f.start()
	f.compose("stop", "--timeout", "15")
	restored := f.snapshot()
	require.Equal(t, 1, imageAccountCount(t, restored))
	restoredKey, err := services.LoadEncryptionKey(restored)
	require.NoError(t, err)
	require.Equal(t, key, restoredKey)
	matches, err := filepath.Glob(filepath.Join(restored, "linkwy.db.bak-*"))
	require.NoError(t, err)
	require.Len(t, matches, 1)
	assertFixturePassword(t, restored, originalFixturePassword)
	aside := t.TempDir()
	require.NoError(t, os.Rename(matches[0], filepath.Join(aside, "linkwy.db")))
	assertFixturePassword(t, aside, laterPassword)
	f.start()
	status, _ := f.get("/setup")
	require.Equal(t, http.StatusNotFound, status)
	reader, _, finish := engineRequest(t, "/containers/"+f.id()+"/exec", map[string]any{"AttachStdin": true, "AttachStdout": true, "AttachStderr": true, "Tty": true, "Cmd": []string{"/linkwy", "admin"}})
	var created struct{ ID string }
	require.NoError(t, json.NewDecoder(reader).Decode(&created))
	finish()
	reader, input, finish := engineRequest(t, "/exec/"+created.ID+"/start", map[string]any{"Detach": false, "Tty": true})
	var prompt strings.Builder
	for !strings.HasSuffix(prompt.String(), "Type password or factor: ") {
		b, err := reader.ReadByte()
		require.NoError(t, err)
		require.Less(t, prompt.Len(), 8192)
		prompt.WriteByte(b)
	}
	require.NotContains(t, prompt.String(), "Create the first administrator")
	_, err = io.WriteString(input, "cancel\n")
	require.NoError(t, err)
	_, err = io.ReadAll(reader)
	require.NoError(t, err)
	finish()
	f.compose("stop", "--timeout", "15")
	require.Equal(t, 1, imageAccountCount(t, f.snapshot()))
}

func TestServerImageGuards(t *testing.T) {
	f := newImageFixture(t)
	version := os.Getenv("LINKWY_TEST_VERSION")
	require.NotEmpty(t, version)
	require.NotEqual(t, "dev", version, "test a release VERSION")
	require.Equal(t, "linkwy "+version, imageDocker(t, "run", "--rm", "--pull=never", "--platform", f.platform, f.image, "version"))
	f.start()
	bootstrapImageAdmin(t, f.id())
	for _, tt := range []struct {
		path   string
		status int
		body   string
	}{
		{"/up", http.StatusOK, "ok"},
		{"/robots.txt", http.StatusOK, "User-agent: *\nDisallow: /\n"},
		{"/setup", http.StatusNotFound, ""},
		{"/dev/components", http.StatusNotFound, ""},
		{"/dev/scripts", http.StatusNotFound, ""},
	} {
		t.Run(tt.path, func(t *testing.T) {
			status, body := f.get(tt.path)
			require.Equal(t, tt.status, status)
			if tt.body != "" {
				require.Equal(t, tt.body, body)
			}
		})
	}
	status, body := f.get("/admin/user")
	require.Contains(t, []int{http.StatusUnauthorized, http.StatusSeeOther, http.StatusFound}, status)
	require.NotContains(t, body, "image-fixture@example.invalid")
	require.NotContains(t, body, "Image fixture admin")
	out, err := imageCommand(t, nil, "run", "--rm", "--pull=never", "--platform", f.platform, "--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--env", "LW_DATA_DIR=/unwritable", f.image)
	require.Error(t, err, "an unwritable data location must stop startup: %s", out)
	require.Contains(t, string(out), "read-only file system")
}

// Only the explicitly marked example is uncommented; config parsing never starts a replica.
func testLitestreamExample(t *testing.T, f *imageFixture) {
	t.Helper()
	content, err := os.ReadFile(f.file)
	require.NoError(t, err)
	lines := strings.Split(string(content), "\n")
	enabled := false
	for i, line := range lines {
		if strings.HasPrefix(line, "  # litestream:") || line == "# secrets:" {
			enabled = true
		}
		if enabled && strings.HasPrefix(line, "  # ") {
			lines[i] = "  " + strings.TrimPrefix(line, "  # ")
		} else if enabled && strings.HasPrefix(line, "# ") {
			lines[i] = strings.TrimPrefix(line, "# ")
		}
		if line == "volumes:" {
			enabled = false
		}
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "compose.yml")
	require.NoError(t, os.WriteFile(file, []byte(strings.Join(lines, "\n")), 0600))
	config := filepath.Join(dir, "litestream.yml")
	credentials := filepath.Join(dir, "credentials")
	require.NoError(t, os.WriteFile(config, []byte("dbs:\n  - path: /data/linkwy.db\n    replicas:\n      - url: s3://fixture.invalid/database\n"), 0600))
	require.NoError(t, os.WriteFile(credentials, []byte("invented fixture credentials"), 0600))
	env := append(append([]string{}, f.env...), "LITESTREAM_IMAGE=litestream/litestream@sha256:"+strings.Repeat("a", 64), "LITESTREAM_CONFIG="+config, "LITESTREAM_CREDENTIALS="+credentials)
	out, err := imageCommand(t, env, "compose", "--env-file", "/dev/null", "-p", f.project, "-f", file, "config", "--format", "json")
	require.NoError(t, err, "Litestream config: %s", out)
	var result struct {
		Services map[string]struct {
			Volumes []struct{ Source, Target string }
			Secrets []struct{ Source string }
		}
		Secrets map[string]struct{ File string }
	}
	require.NoError(t, json.Unmarshal(out, &result))
	require.Len(t, result.Services, 2)
	require.Equal(t, result.Services["linkwy"].Volumes[0].Source, result.Services["litestream"].Volumes[0].Source)
	require.Equal(t, "/data", result.Services["litestream"].Volumes[0].Target)
	require.Equal(t, config, result.Services["litestream"].Volumes[1].Source)
	require.Equal(t, credentials, result.Secrets["replica_credentials"].File)
	require.Equal(t, "replica_credentials", result.Services["litestream"].Secrets[0].Source)
}
