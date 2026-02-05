package main

import (
	"context"
	"iter"
	"os"

	cc "github.com/takanoriyanagitani/go-import-checker-cel"
	ce "github.com/takanoriyanagitani/go-import-checker-cel/checker/cel"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/singlechecker"
)

//nolint:gochecknoglobals
var cfg ce.Config = ce.ConfigEmpty

func sub(ctx context.Context, pass *analysis.Pass, cel string) error {
	env, err := cfg.ToEnv()
	if nil != err {
		return err
	}

	cenv := ce.CelEnv{Env: env}
	parsed, err := cenv.Parse(cel)
	if nil != err {
		return err
	}

	ast := ce.CelAst{Ast: parsed}
	checked, err := ast.IntoChecked(cenv.Env)
	if nil != err {
		return err
	}

	prog, err := cenv.Program(checked)
	if nil != err {
		return err
	}

	var irep cc.ImportReporter = prog.ToReporter()
	var frep cc.FileReporter = irep.ToFileReporter()
	var rrep cc.RawReporter = frep.ToRaw().ToRawReporter()

	var reports iter.Seq2[analysis.Diagnostic, error] = rrep(
		ctx,
		pass,
	)

	for rep, e := range reports {
		if nil != e {
			return e
		}

		pass.Report(rep)
	}

	return nil
}

func main() {
	var cel string = os.Getenv("ENV_CEL_PROGRAM")

	ana := &analysis.Analyzer{
		Name: "import_checker_cel",
		Doc:  "Generic import checker using cel",
		Run: func(pass *analysis.Pass) (any, error) {
			e := sub(context.Background(), pass, cel)
			return nil, e
		},
	}

	singlechecker.Main(ana)
}
