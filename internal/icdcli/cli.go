package icdcli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
)

type kvFlag url.Values

func (f *kvFlag) String() string {
	return url.Values(*f).Encode()
}

func (f *kvFlag) Set(value string) error {
	key, val, ok := strings.Cut(value, "=")
	if !ok || strings.TrimSpace(key) == "" {
		return fmt.Errorf("expected key=value, got %q", value)
	}
	url.Values(*f).Add(strings.TrimSpace(key), val)
	return nil
}

func Main(args []string, out io.Writer, errOut io.Writer) int {
	if err := run(args, out, errOut); err != nil {
		_, _ = fmt.Fprintln(errOut, "error:", err)
		return 1
	}
	return 0
}

func run(args []string, out io.Writer, errOut io.Writer) error {
	if err := loadDotEnv(".env"); err != nil {
		return fmt.Errorf("load .env: %w", err)
	}

	cfg := defaultConfig()
	global := flag.NewFlagSet("icd", flag.ContinueOnError)
	global.SetOutput(errOut)
	global.StringVar(&cfg.ClientID, "client-id", cfg.ClientID, "WHO ICD API client id (or WHO_ICD_CLIENT_ID)")
	global.StringVar(&cfg.ClientSecret, "client-secret", cfg.ClientSecret, "WHO ICD API client secret (or WHO_ICD_CLIENT_SECRET)")
	global.StringVar(&cfg.BaseURL, "base-url", cfg.BaseURL, "ICD API base URL")
	global.StringVar(&cfg.TokenURL, "token-url", cfg.TokenURL, "OAuth token URL")
	global.StringVar(&cfg.APIVersion, "api-version", cfg.APIVersion, "ICD API major version header")
	global.StringVar(&cfg.Language, "lang", cfg.Language, "Accept-Language code")
	global.StringVar(&cfg.ReleaseID, "release", cfg.ReleaseID, "ICD release id")
	global.StringVar(&cfg.Linearization, "linearization", cfg.Linearization, "ICD-11 linearization name")
	global.BoolVar(&cfg.Pretty, "pretty", cfg.Pretty, "pretty-print JSON output")
	global.BoolVar(&cfg.NoCache, "no-cache", cfg.NoCache, "do not read or write cached OAuth tokens")
	help := global.Bool("help", false, "show help")

	if err := global.Parse(args); err != nil {
		return err
	}
	if *help {
		printUsage(out)
		return nil
	}

	rest := global.Args()
	if len(rest) == 0 {
		printUsage(out)
		return nil
	}

	command := rest[0]
	commandArgs := rest[1:]
	client := NewClient(cfg)

	switch command {
	case "search":
		return runSearch(context.Background(), cfg, client, commandArgs, out, errOut)
	case "get":
		return runGet(context.Background(), cfg, client, commandArgs, out, errOut)
	case "codeinfo":
		return runCodeInfo(context.Background(), cfg, client, commandArgs, out, errOut)
	case "lookup":
		return runLookup(context.Background(), cfg, client, commandArgs, out, errOut)
	case "autocode":
		return runAutoCode(context.Background(), cfg, client, commandArgs, out, errOut)
	case "releases":
		return runReleases(context.Background(), cfg, client, commandArgs, out, errOut)
	case "raw":
		return runRaw(context.Background(), cfg, client, commandArgs, out, errOut)
	case "help", "-h", "--help":
		printUsage(out)
		return nil
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}

func runSearch(ctx context.Context, cfg Config, client *Client, args []string, out io.Writer, errOut io.Writer) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	fs.SetOutput(errOut)
	foundation := fs.Bool("foundation", false, "search the ICD-11 foundation instead of the configured linearization")
	summary := fs.Bool("summary", false, "print a compact result summary")
	flexible := fs.Bool("flexible", false, "use flexible search")
	keywords := fs.Bool("keywords", false, "include keyword suggestions")
	flat := fs.Bool("flat", true, "return flat result list")
	highlight := fs.Bool("highlight", true, "enable highlighted matches")
	medicalCoding := fs.Bool("medical-coding", true, "search in medical coding mode")
	chapter := fs.String("chapter", "", "chapter filter, such as 01;02;21")
	properties := fs.String("properties", "", "properties to search when medical-coding=false")
	subtrees := fs.String("subtrees", "", "comma-separated subtree URI filter")
	foundationDesc := fs.Bool("foundation-descendants", false, "use foundation descendants for subtree filtering")
	if err := fs.Parse(args); err != nil {
		return err
	}
	queryText := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if queryText == "" {
		return fmt.Errorf("search requires a query")
	}

	query := url.Values{}
	query.Set("q", queryText)
	addBool(query, "includeKeywordResult", *keywords)
	addBool(query, "flatResults", *flat)
	addBool(query, "highlightingEnabled", *highlight)
	if *subtrees != "" {
		query.Set("subtreesFilter", *subtrees)
		addBool(query, "subtreeFilterUsesFoundationDescendants", *foundationDesc)
	}
	if *chapter != "" {
		query.Set("chapterFilter", *chapter)
	}
	if *foundation {
		endpoint := "/icd/entity/search"
		data, _, err := client.Get(ctx, endpoint, query)
		return writeResponse(out, data, cfg.Pretty, *summary, err)
	}

	addBool(query, "useFlexisearch", *flexible)
	addBool(query, "medicalCodingMode", *medicalCoding)
	if *properties != "" {
		query.Set("propertiesToBeSearched", *properties)
	}

	endpoint := linearizationEndpoint(cfg, "search")
	data, _, err := client.Get(ctx, endpoint, query)
	return writeResponse(out, data, cfg.Pretty, *summary, err)
}

func runGet(ctx context.Context, cfg Config, client *Client, args []string, out io.Writer, errOut io.Writer) error {
	fs := flag.NewFlagSet("get", flag.ContinueOnError)
	fs.SetOutput(errOut)
	foundation := fs.Bool("foundation", false, "get an ICD-11 foundation entity")
	icd10 := fs.Bool("icd10", false, "get an ICD-10 category")
	summary := fs.Bool("summary", false, "print a compact entity summary")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("get requires exactly one entity id, code, URI, or URL")
	}
	endpoint := entityEndpoint(cfg, *foundation, *icd10, fs.Arg(0))
	data, _, err := client.Get(ctx, endpoint, nil)
	return writeResponse(out, data, cfg.Pretty, *summary, err)
}

func runCodeInfo(ctx context.Context, cfg Config, client *Client, args []string, out io.Writer, errOut io.Writer) error {
	fs := flag.NewFlagSet("codeinfo", flag.ContinueOnError)
	fs.SetOutput(errOut)
	summary := fs.Bool("summary", false, "print a compact summary")
	flexible := fs.Bool("flexible", false, "allow flexible postcoordination values")
	terminal := fs.Bool("terminal", false, "convert to terminal codes")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("codeinfo requires exactly one code")
	}
	query := url.Values{}
	addBool(query, "flexiblemode", *flexible)
	addBool(query, "convertToTerminalCodes", *terminal)
	endpoint := linearizationEndpoint(cfg, "codeinfo", fs.Arg(0))
	data, _, err := client.Get(ctx, endpoint, query)
	return writeResponse(out, data, cfg.Pretty, *summary, err)
}

func runLookup(ctx context.Context, cfg Config, client *Client, args []string, out io.Writer, errOut io.Writer) error {
	fs := flag.NewFlagSet("lookup", flag.ContinueOnError)
	fs.SetOutput(errOut)
	summary := fs.Bool("summary", false, "print a compact summary")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("lookup requires exactly one foundation URI")
	}
	query := url.Values{}
	query.Set("foundationUri", fs.Arg(0))
	endpoint := linearizationEndpoint(cfg, "lookup")
	data, _, err := client.Get(ctx, endpoint, query)
	return writeResponse(out, data, cfg.Pretty, *summary, err)
}

func runAutoCode(ctx context.Context, cfg Config, client *Client, args []string, out io.Writer, errOut io.Writer) error {
	fs := flag.NewFlagSet("autocode", flag.ContinueOnError)
	fs.SetOutput(errOut)
	foundation := fs.Bool("foundation", false, "autocode against the ICD-11 foundation")
	summary := fs.Bool("summary", false, "print a compact result summary")
	subtrees := fs.String("subtrees", "", "comma-separated subtree URI filter")
	threshold := fs.String("threshold", "", "minimum match threshold between 0 and 1")
	if err := fs.Parse(args); err != nil {
		return err
	}
	searchText := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if searchText == "" {
		return fmt.Errorf("autocode requires text")
	}

	query := url.Values{}
	query.Set("searchText", searchText)
	if *subtrees != "" {
		query.Set("subtreesFilter", *subtrees)
	}
	if *threshold != "" {
		query.Set("matchThreshold", *threshold)
	}

	endpoint := linearizationEndpoint(cfg, "autocode")
	if *foundation {
		endpoint = "/icd/entity/autocode"
	}
	data, _, err := client.Get(ctx, endpoint, query)
	return writeResponse(out, data, cfg.Pretty, *summary, err)
}

func runReleases(ctx context.Context, cfg Config, client *Client, args []string, out io.Writer, errOut io.Writer) error {
	fs := flag.NewFlagSet("releases", flag.ContinueOnError)
	fs.SetOutput(errOut)
	icd10 := fs.Bool("icd10", false, "list ICD-10 releases")
	summary := fs.Bool("summary", false, "print a compact summary")
	if err := fs.Parse(args); err != nil {
		return err
	}
	endpoint := releasesEndpoint(cfg, *icd10)
	data, _, err := client.Get(ctx, endpoint, nil)
	return writeResponse(out, data, cfg.Pretty, *summary, err)
}

func runRaw(ctx context.Context, cfg Config, client *Client, args []string, out io.Writer, errOut io.Writer) error {
	fs := flag.NewFlagSet("raw", flag.ContinueOnError)
	fs.SetOutput(errOut)
	params := kvFlag(url.Values{})
	fs.Var(&params, "param", "query parameter as key=value; repeatable")
	summary := fs.Bool("summary", false, "print a compact summary")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("raw requires exactly one endpoint path or URL")
	}
	data, _, err := client.Get(ctx, fs.Arg(0), url.Values(params))
	return writeResponse(out, data, cfg.Pretty, *summary, err)
}

func writeResponse(out io.Writer, data []byte, pretty bool, summary bool, err error) error {
	if err != nil {
		return err
	}
	if summary {
		return writeSummary(out, data)
	}
	return writeJSON(out, data, pretty)
}

func printUsage(out io.Writer) {
	_, _ = fmt.Fprint(out, `icd is a Go CLI for the WHO ICD API v2.

Credentials:
  export WHO_ICD_CLIENT_ID="..."
  export WHO_ICD_CLIENT_SECRET="..."
  # or put those keys in .env in the current directory

Usage:
  icd [global flags] <command> [command flags] [args]

Global flags:
  -lang string             response language code (default en)
  -release string          release id for release-specific endpoints (default 2026-01)
  -linearization string    ICD-11 linearization (default mms)
  -client-id string        ICD API client id
  -client-secret string    ICD API client secret
  -base-url string         API base URL (default https://id.who.int)
  -token-url string        OAuth token URL
  -pretty                  pretty-print JSON (default true)
  -no-cache                skip cached OAuth token

Commands:
  search     Search ICD-11 MMS or foundation text
  get        Get an entity by id, code, URI, or endpoint URL
  codeinfo   Look up an ICD-11 code or postcoordinated code
  lookup     Map a foundation URI into the configured linearization
  autocode   Get best matching entity for diagnostic text
  releases   List supported releases
  raw        Call any GET endpoint path or URL

Output:
  JSON is the default. Add --summary to supported commands for compact text.

Examples:
  icd search cholera
  icd search --summary "type 2 diabetes"
  icd get --summary 1435254666
  icd codeinfo 1A00
  icd lookup http://id.who.int/icd/entity/257068234
  icd raw -param q=cholera /icd/release/11/2026-01/mms/search
`)
}

func init() {
	flag.CommandLine.SetOutput(os.Stderr)
}
