package alang

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammargen"
	"github.com/odvcencio/gotreesitter/grammars"
)

func collectSampleFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "examples", "*", "*.al"))
	if err != nil {
		t.Fatalf("glob examples: %v", err)
	}
	sample := filepath.Join("..", "vscode", "sample.al")
	files = append(files, sample)
	sort.Strings(files)
	if len(files) == 0 {
		t.Fatal("no .al files found")
	}
	return files
}

func assertNoErrors(t *testing.T, lang *gotreesitter.Language, n *gotreesitter.Node, name string) {
	t.Helper()
	if n == nil {
		t.Fatalf("%s: nil root node", name)
	}
	if n.HasError() {
		t.Fatalf("%s: parse tree has errors:\n%s", name, n.SExpr(lang))
	}
	var walk func(cur *gotreesitter.Node)
	walk = func(cur *gotreesitter.Node) {
		if cur.IsError() || cur.IsMissing() {
			t.Fatalf("%s: found error/missing node %q at [%d:%d]",
				name, cur.Type(lang), cur.StartByte(), cur.EndByte())
		}
		for i := 0; i < cur.ChildCount(); i++ {
			walk(cur.Child(i))
		}
	}
	walk(n)
}

func parseCheck(t *testing.T, parser *gotreesitter.Parser, lang *gotreesitter.Language, name, src string) *gotreesitter.Tree {
	t.Helper()
	tree, err := parser.Parse([]byte(src))
	if err != nil {
		t.Fatalf("%s: parse error: %v", name, err)
	}
	root := tree.RootNode()
	assertNoErrors(t, lang, root, name)
	if got, want := root.EndByte(), uint32(len(src)); got != want {
		t.Fatalf("%s: root end byte = %d, want %d", name, got, want)
	}
	return tree
}

func TestLanguageAndRegistry(t *testing.T) {
	lang, err := Language()
	if err != nil {
		t.Fatalf("Language(): %v", err)
	}
	if lang == nil {
		t.Fatal("Language() returned nil")
	}
	if lang.ExternalScanner == nil {
		t.Fatal("Language().ExternalScanner is nil")
	}

	entry := grammars.DetectLanguage("script.al")
	if entry == nil || entry.Name != "alang" {
		t.Fatalf("DetectLanguage(script.al) = %+v, want alang", entry)
	}
	byName := grammars.DetectLanguageByName("alang")
	if byName == nil || byName.Name != "alang" {
		t.Fatalf("DetectLanguageByName(alang) = %+v, want alang", byName)
	}
	byAlias := grammars.DetectLanguageByName("al")
	if byAlias == nil || byAlias.Name != "alang" {
		t.Fatalf("DetectLanguageByName(al) = %+v, want alang", byAlias)
	}
}

func TestBlobMatchesAlangGrammar(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	genLang, err := grammargen.GenerateLanguageWithContext(ctx, AlangGrammar())
	if err != nil {
		t.Fatalf("GenerateLanguageWithContext: %v", err)
	}
	genBlob, err := gotreesitter.EncodeLanguageBlob(genLang)
	if err != nil {
		t.Fatalf("EncodeLanguageBlob: %v", err)
	}
	if !bytes.Equal(genBlob, alangBlob) {
		t.Fatal("embedded grammar_blobs/alang.bin is out of sync with AlangGrammar(); run `go run ./internal/gen`")
	}
}

func TestParseAllExampleFiles(t *testing.T) {
	lang, err := Language()
	if err != nil {
		t.Fatalf("Language(): %v", err)
	}
	parser := gotreesitter.NewParser(lang)

	for _, f := range collectSampleFiles(t) {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		parseCheck(t, parser, lang, f, string(src))
	}
}

func TestGrammarConstructs(t *testing.T) {
	lang, err := Language()
	if err != nil {
		t.Fatalf("Language(): %v", err)
	}
	parser := gotreesitter.NewParser(lang)

	cases := []struct {
		name     string
		src      string
		wantSExp string
	}{
		{
			name:     "statements_and_destructuring",
			src:      "x = 42\na, b = 1, 2\nawait = 10\npass\n1,\n1, 2,\nreturn\nreturn a, b\n",
			wantSExp: "(program (assignment (target_list (identifier)) (integer)) (assignment (target_list (identifier) (identifier)) (expression_list (integer) (integer))) (assignment (target_list (identifier)) (integer)) (pass_statement) (expression_statement (expression_list (integer))) (expression_statement (expression_list (integer) (integer))) (return_statement) (return_statement (expression_list (identifier) (identifier))))",
		},
		{
			name:     "numbers_and_constants",
			src:      "n = 1_000_000\nf1 = 3.14\nf2 = .5\nf3 = 1e-3\nf4 = 2.5E+2\nflags = [True, False, None]\n",
			wantSExp: "(program (assignment (target_list (identifier)) (integer)) (assignment (target_list (identifier)) (float)) (assignment (target_list (identifier)) (float)) (assignment (target_list (identifier)) (float)) (assignment (target_list (identifier)) (float)) (assignment (target_list (identifier)) (list (true) (false) (none))))",
		},
		{
			name: "functions_decorators_annotations",
			src: "@tool\n" +
				"@tool(\"Search docs.\")\n" +
				"def search(query: \"the query\", limit: int | None = 5, tags: list[str] = [], *rest) -> str | None:\n" +
				"    \"\"\"Docstring.\"\"\"\n" +
				"    return query\n" +
				"def one_line(x): return x + 1\n",
		},
		{
			name: "control_flow_blank_lines_and_single_line",
			src: "if a < 0:\n" +
				"    \"neg\"\n" +
				"\n" +
				"elif a == 0:\n" +
				"    \"zero\"\n" +
				"\n" +
				"else:\n" +
				"    \"pos\"\n" +
				"\n" +
				"if ok: pass\n" +
				"\n" +
				"elif alt: y = 1\n" +
				"\n" +
				"else: z = 2\n" +
				"\n" +
				"for k, v in items(d):\n" +
				"    print(k, v)\n" +
				"\n" +
				"try:\n" +
				"    parse_json(raw)\n" +
				"\n" +
				"except err:\n" +
				"    error(\"bad:\", err)\n" +
				"\n" +
				"try: 1 / 0\n" +
				"except: \"fallback\"\n",
		},
		{
			name:     "precedence_pipe_ternary_lambda_bool_compare_power",
			src:      "a |> b |> c\nx if cond else y if c2 else z\nlambda x, y=1, *rest: x if y else 0\nnot a or b and c\n1 < x <= 10 and x not in ys and z is not None\nd1 | d2 + 1\n2 ** 3 ** 2\n2 ** -1\n-2 ** 2\n+x - -y * z // w % k\n",
			wantSExp: "(program (expression_statement (pipe_expression (pipe_expression (identifier) (identifier)) (identifier))) (expression_statement (conditional_expression (identifier) (identifier) (conditional_expression (identifier) (identifier) (identifier)))) (expression_statement (lambda (lambda_parameters (lambda_parameter (identifier)) (lambda_parameter (identifier) (integer)) (lambda_parameter (identifier))) (conditional_expression (identifier) (identifier) (integer)))) (expression_statement (boolean_operator (not_operator (identifier)) (boolean_operator (identifier) (identifier)))) (expression_statement (boolean_operator (boolean_operator (comparison_operator (integer) (identifier) (integer)) (comparison_operator (identifier) (identifier))) (comparison_operator (identifier) (none)))) (expression_statement (binary_operator (identifier) (binary_operator (identifier) (integer)))) (expression_statement (binary_operator (integer) (binary_operator (integer) (integer)))) (expression_statement (binary_operator (integer) (unary_operator (integer)))) (expression_statement (unary_operator (binary_operator (integer) (integer)))) (expression_statement (binary_operator (unary_operator (identifier)) (binary_operator (binary_operator (binary_operator (unary_operator (identifier)) (identifier)) (identifier)) (identifier)))))",
		},
		{
			name:     "spawn_and_soft_keyword_await",
			src:      "job = spawn fetch(u) |> summarize\nfirst = await job\nboth = await [job, other]\ncfg = await {\"k\": spawn f()}\nnested = await await x\nquick = await(job, timeout=5)\nsub = await - 1\nattr = obj.await\n",
			wantSExp: "(program (assignment (target_list (identifier)) (spawn_expression (pipe_expression (call (identifier) (argument_list (identifier))) (identifier)))) (assignment (target_list (identifier)) (await_expression (identifier))) (assignment (target_list (identifier)) (await_expression (list (identifier) (identifier)))) (assignment (target_list (identifier)) (await_expression (dict (pair (string (string_start) (string_content) (string_end)) (spawn_expression (call (identifier) (argument_list))))))) (assignment (target_list (identifier)) (await_expression (await_expression (identifier)))) (assignment (target_list (identifier)) (call (identifier) (argument_list (identifier) (keyword_argument (identifier) (integer))))) (assignment (target_list (identifier)) (binary_operator (identifier) (integer))) (assignment (target_list (identifier)) (attribute (identifier) (identifier))))",
		},
		{
			name: "comprehensions_spreads_slices",
			src: "xs = [*a, 1, *b]\n" +
				"d = {**base, \"k\": v}\n" +
				"s = text[1:5:2]\n" +
				"rev = text[::-1]\n" +
				"sq = [x * x for x in range(10) if x % 2 == 0 if x > 0]\n" +
				"mp = {k: v for k, v in items(d)}\n" +
				"total = sum(x for x in xs)\n" +
				"f(1, *args, key=val)\n",
		},
		{
			name: "fstring_templates_raw_triple_concat",
			src: "a = \"hello\\nworld\"\n" +
				"b = 'it\\'s ok'\n" +
				"c = r\"C:\\raw\\path\\\"\n" +
				"d = \"\"\"\n    line one\n    line \"\"two\"\"\n    \"\"\"\n" +
				"e = '''single triple'''\n" +
				"f = \"hello \" \"world\"\n" +
				"g = \"prefix: \" f\"{val}\"\n" +
				"s1 = f\"hi {name!r} {{lit}} {d['key']} {d[\"same\"]}\"\n" +
				"s2 = f\"\"\"\n    {for i, item in enumerate(items)}\n    {if item.ok}\n    {i}: {item.name}\n    {elif item.warn}\n    warn: {item.name}\n    {else}\n    skip\n    {end}\n    {end}\n    \"\"\"\n" +
				"s3 = f\"{for_each(x)} {end + 1}\"\n" +
				"s4 = f\"dict: { {'a': 1} | {'b': 2} }\"\n" +
				"s5 = f\"triple brace {{{x}}}\"\n",
		},
		{
			name:     "four_col_tabs_and_mixed_indent",
			src:      "def outer():\n\tif True:\n\t    x = 1\n    y = 2\n",
			wantSExp: "(program (function_definition (identifier) (parameters) (block (if_statement (true) (block (assignment (target_list (identifier)) (integer)))) (assignment (target_list (identifier)) (integer)))))",
		},
		{
			name: "backslash_continuation_bracketed_multiline_and_eof_dedent",
			src: "total = 1 + \\\n" +
				"    2 + \\\n" +
				"    3\n" +
				"res = (\n" +
				"    10\n" +
				"    + 20\n" +
				")\n" +
				"def f():\n" +
				"    if True:\n" +
				"        x = 1",
		},
		{
			name: "empty_and_comment_only",
			src:  "# comment only\n",
		},
		{
			name: "empty_program",
			src:  "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tree := parseCheck(t, parser, lang, tc.name, tc.src)
			if tc.wantSExp != "" {
				if got := tree.RootNode().SExpr(lang); got != tc.wantSExp {
					t.Fatalf("SExpr mismatch:\n got: %s\nwant: %s", got, tc.wantSExp)
				}
			}
		})
	}
}

func TestScannerSerializationRoundTrip(t *testing.T) {
	lang, err := Language()
	if err != nil {
		t.Fatalf("Language(): %v", err)
	}
	sc := newAlangScanner(lang)
	payload := sc.Create()
	defer sc.Destroy(payload)

	state := payload.(*alangScannerState)
	state.Indents = []uint16{0, 4, 8, 12}
	state.Delimiters = []delimiterFlags{
		flagFormat | flagDoubleQuote | flagTriple,
		flagSingleQuote,
	}
	state.InsideInterpolatedString = false

	buf := make([]byte, 256)
	n1 := sc.Serialize(payload, buf)
	if n1 <= 0 {
		t.Fatalf("Serialize returned %d, want > 0", n1)
	}

	payload2 := sc.Create()
	defer sc.Destroy(payload2)
	sc.Deserialize(payload2, buf[:n1])

	buf2 := make([]byte, 256)
	n2 := sc.Serialize(payload2, buf2)
	if n1 != n2 || !bytes.Equal(buf[:n1], buf2[:n2]) {
		t.Fatalf("round-trip mismatch: %x vs %x", buf[:n1], buf2[:n2])
	}

	// Undersized buffer fails closed by returning 0.
	if nTiny := sc.Serialize(payload, make([]byte, 2)); nTiny != 0 {
		t.Fatalf("undersized Serialize returned %d, want 0", nTiny)
	}

	// Empty snapshot resets to initial state.
	sc.Deserialize(payload2, nil)
	n3 := sc.Serialize(payload2, buf2)
	if n3 != 2 || buf2[0] != 0 || buf2[1] != 0 {
		t.Fatalf("empty deserialize serialized to %x, want [0 0]", buf2[:n3])
	}
}

func TestIncrementalEdits(t *testing.T) {
	lang, err := Language()
	if err != nil {
		t.Fatalf("Language(): %v", err)
	}
	parser := gotreesitter.NewParser(lang)

	initial := []byte("def greet(name: str) -> str:\n    msg = f\"hi {name}\"\n    return msg\n")
	tree, err := parser.Parse(initial)
	if err != nil {
		t.Fatalf("initial parse: %v", err)
	}
	assertNoErrors(t, lang, tree.RootNode(), "initial")

	// Edit 1: replace `hi {name}` with `hello {name!r}` inside the f-string.
	oldSub := []byte("hi {name}")
	newSub := []byte("hello {name!r}")
	idx := bytes.Index(initial, oldSub)
	if idx < 0 {
		t.Fatal("substring not found")
	}
	edited1 := make([]byte, 0, len(initial)-len(oldSub)+len(newSub))
	edited1 = append(edited1, initial[:idx]...)
	edited1 = append(edited1, newSub...)
	edited1 = append(edited1, initial[idx+len(oldSub):]...)

	col := uint32(idx - bytes.IndexByte(initial, '\n') - 1)
	tree.Edit(gotreesitter.InputEdit{
		StartByte:   uint32(idx),
		OldEndByte:  uint32(idx + len(oldSub)),
		NewEndByte:  uint32(idx + len(newSub)),
		StartPoint:  gotreesitter.Point{Row: 1, Column: col},
		OldEndPoint: gotreesitter.Point{Row: 1, Column: col + uint32(len(oldSub))},
		NewEndPoint: gotreesitter.Point{Row: 1, Column: col + uint32(len(newSub))},
	})

	incTree1, err := parser.ParseIncremental(edited1, tree)
	if err != nil {
		t.Fatalf("incremental parse 1: %v", err)
	}
	freshTree1, err := parser.Parse(edited1)
	if err != nil {
		t.Fatalf("fresh parse 1: %v", err)
	}
	assertNoErrors(t, lang, incTree1.RootNode(), "inc1")
	if got, want := incTree1.RootNode().SExpr(lang), freshTree1.RootNode().SExpr(lang); got != want {
		t.Fatalf("incremental 1 mismatch:\n got: %s\nwant: %s", got, want)
	}

	// Edit 2: append an if branch at the end of the function body.
	insert := []byte("    if name:\n        return msg\n")
	pos := uint32(len(edited1))
	edited2 := append(append([]byte{}, edited1...), insert...)
	incTree1.Edit(gotreesitter.InputEdit{
		StartByte:   pos,
		OldEndByte:  pos,
		NewEndByte:  pos + uint32(len(insert)),
		StartPoint:  gotreesitter.Point{Row: 3, Column: 0},
		OldEndPoint: gotreesitter.Point{Row: 3, Column: 0},
		NewEndPoint: gotreesitter.Point{Row: 5, Column: 0},
	})

	incTree2, err := parser.ParseIncremental(edited2, incTree1)
	if err != nil {
		t.Fatalf("incremental parse 2: %v", err)
	}
	freshTree2, err := parser.Parse(edited2)
	if err != nil {
		t.Fatalf("fresh parse 2: %v", err)
	}
	assertNoErrors(t, lang, incTree2.RootNode(), "inc2")
	if got, want := incTree2.RootNode().SExpr(lang), freshTree2.RootNode().SExpr(lang); got != want {
		t.Fatalf("incremental 2 mismatch:\n got: %s\nwant: %s", got, want)
	}
}

func TestQueriesCompileAndMatch(t *testing.T) {
	lang, err := Language()
	if err != nil {
		t.Fatalf("Language(): %v", err)
	}

	for _, name := range []string{"highlights.scm", "locals.scm", "tags.scm", "folds.scm", "indents.scm"} {
		src, err := os.ReadFile(filepath.Join("queries", name))
		if err != nil {
			t.Fatalf("read queries/%s: %v", name, err)
		}
		if _, err := gotreesitter.NewQuery(string(src), lang); err != nil {
			t.Fatalf("compile queries/%s: %v", name, err)
		}
	}

	samplePath := filepath.Join("..", "vscode", "sample.al")
	src, err := os.ReadFile(samplePath)
	if err != nil {
		t.Fatalf("read %s: %v", samplePath, err)
	}
	parser := gotreesitter.NewParser(lang)
	tree, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse sample.al: %v", err)
	}

	hq, err := gotreesitter.NewQuery(HighlightQuery(), lang)
	if err != nil {
		t.Fatalf("NewQuery highlights: %v", err)
	}
	hMatches := hq.Execute(tree)
	if len(hMatches) == 0 {
		t.Fatal("expected highlight query matches on sample.al, got 0")
	}

	lq, err := gotreesitter.NewQuery(LocalsQuery(), lang)
	if err != nil {
		t.Fatalf("NewQuery locals: %v", err)
	}
	if matches := lq.Execute(tree); len(matches) == 0 {
		t.Fatal("expected locals query matches on sample.al, got 0")
	}

	tq, err := gotreesitter.NewQuery(TagsQuery(), lang)
	if err != nil {
		t.Fatalf("NewQuery tags: %v", err)
	}
	if matches := tq.Execute(tree); len(matches) == 0 {
		t.Fatal("expected tags query matches on sample.al, got 0")
	}
}
