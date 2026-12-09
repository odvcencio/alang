// Command gen compiles AlangGrammar() into grammar_blobs/alang.bin.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	alang "github.com/agentlanguage/alang/editors/tree-sitter-alang"
	"github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammargen"
)

func main() {
	outPath := flag.String("out", filepath.Join("grammar_blobs", "alang.bin"), "output path for compiled grammar blob")
	exportJSON := flag.String("export-json", "", "optional path to write exported grammar.json")
	flag.Parse()

	g := alang.AlangGrammar()

	if *exportJSON != "" {
		jsonBytes, err := grammargen.ExportGrammarJSON(g)
		if err != nil {
			log.Fatalf("export grammar.json: %v", err)
		}
		if err := os.WriteFile(*exportJSON, jsonBytes, 0o644); err != nil {
			log.Fatalf("write %s: %v", *exportJSON, err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	lang, err := grammargen.GenerateLanguageWithContext(ctx, g)
	if err != nil {
		log.Fatalf("generate language: %v", err)
	}

	blob, err := gotreesitter.EncodeLanguageBlob(lang)
	if err != nil {
		log.Fatalf("encode language blob: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		log.Fatalf("mkdir %s: %v", filepath.Dir(*outPath), err)
	}
	if err := os.WriteFile(*outPath, blob, 0o644); err != nil {
		log.Fatalf("write blob: %v", err)
	}

	fmt.Printf("generated %s (%d bytes, %d states, %d symbols)\n",
		*outPath, len(blob), lang.StateCount, lang.SymbolCount)
}
