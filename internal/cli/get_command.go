package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

const getUsage = "usage: peek get <slug> [--json | --html [--version <n>|latest] [-o <file>]]"

type getFlags struct {
	slug      string
	asJSON    bool
	html      bool
	version   string
	output    string
	hasOutput bool
}

func parseGetFlags(args []string) (getFlags, error) {
	var f getFlags
	var pos []string
	value := func(i *int) (string, error) {
		if *i+1 >= len(args) {
			return "", fmt.Errorf("%s requires a value", args[*i])
		}
		*i++
		return args[*i], nil
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
			f.asJSON = true
		case a == "--html":
			f.html = true
		case a == "--version":
			v, err := value(&i)
			if err != nil {
				return f, err
			}
			f.version = v
		case a == "-o":
			v, err := value(&i)
			if err != nil {
				return f, err
			}
			f.output, f.hasOutput = v, true
		case len(a) > 0 && a[0] == '-':
			return f, fmt.Errorf("unknown flag: %s", a)
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) != 1 {
		return f, fmt.Errorf("%s", getUsage)
	}
	f.slug = pos[0]
	switch {
	case f.asJSON && f.html:
		return f, fmt.Errorf("--json and --html cannot be used together")
	case f.version != "" && !f.html:
		return f, fmt.Errorf("--version requires --html")
	case f.hasOutput && !f.html:
		return f, fmt.Errorf("-o requires --html")
	}
	if f.version == "" {
		f.version = "latest"
	} else if n, err := strconv.Atoi(f.version); f.version != "latest" && (err != nil || n < 1) {
		return f, fmt.Errorf("invalid version %q: use a number or latest", f.version)
	}
	return f, nil
}

// cmdGet shows one page's details, or downloads its HTML with --html.
func cmdGet(args []string) error {
	f, err := parseGetFlags(args)
	if err != nil {
		return err
	}
	seg, err := slugPath(f.slug)
	if err != nil {
		return err
	}
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	c, err := newClient(cfg)
	if err != nil {
		return err
	}
	if f.html {
		return getHTML(c, seg, f)
	}
	resp, err := c.req("GET", "/api/uploads/"+seg, nil, "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return decodeErrorResp(resp)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if f.asJSON {
		var buf bytes.Buffer
		if err := json.Indent(&buf, body, "", "  "); err != nil {
			return err
		}
		fmt.Println(buf.String())
		return nil
	}
	var d struct {
		Slug       string `json:"slug"`
		Name       string `json:"name"`
		Owner      string `json:"owner"`
		Size       int64  `json:"size"`
		Visibility string `json:"visibility"`
		URL        string `json:"url"`
		CreatedAt  int64  `json:"created_at"`
		Version    int    `json:"version"`
	}
	if err := json.Unmarshal(body, &d); err != nil {
		return err
	}
	line := func(k, v string) { fmt.Printf("%-16s %s\n", k+":", v) }
	line("slug", d.Slug)
	line("name", d.Name)
	if d.Owner != "" {
		line("owner", d.Owner)
	}
	line("visibility", d.Visibility)
	line("size", humanSize(d.Size))
	line("version", "v"+strconv.Itoa(d.Version))
	line("created", time.Unix(d.CreatedAt, 0).UTC().Format(time.RFC3339))
	line("url", d.URL)
	return nil
}

func getHTML(c *client, seg string, f getFlags) error {
	name := f.output
	var out io.Writer = os.Stdout
	var file *os.File
	if f.hasOutput && name != "-" {
		var err error
		file, err = os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			if os.IsExist(err) {
				return fmt.Errorf("%s already exists", name)
			}
			return err
		}
		out = file
	}
	fail := func(err error) error {
		if file != nil {
			_ = file.Close()
			_ = os.Remove(name)
		}
		return err
	}
	resp, err := c.req("GET", "/api/uploads/"+seg+"/versions/"+f.version+"/html", nil, "")
	if err != nil {
		return fail(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fail(decodeErrorResp(resp))
	}
	n, err := io.Copy(out, resp.Body)
	if err != nil {
		return fail(err)
	}
	if file != nil {
		if err := file.Close(); err != nil {
			_ = os.Remove(name)
			return err
		}
		fmt.Fprintf(os.Stderr, "wrote %d bytes to %s\n", n, name)
	}
	return nil
}
