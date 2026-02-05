package celchk

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types/ref"
	cc "github.com/takanoriyanagitani/go-import-checker-cel"
)

var (
	ErrUnexpectedType error = errors.New("invalid type got from the program")

	ErrParse   error = errors.New("cel parse error")
	ErrEnv     error = errors.New("cel env error")
	ErrCheck   error = errors.New("cel check error")
	ErrProgram error = errors.New("cel program error")

	ErrUnexpectedIssue error = errors.New("unexpected issue on cel ast check")
	ErrInvalidAst      error = errors.New("invalid cel ast got")

	ErrUnexpectedIssueOnParse error = errors.New("unexpected issue on cel parse")
)

type CelProgram struct{ cel.Program }

func (p CelProgram) EvalRaw(
	ctx context.Context,
	input any,
) (ref.Val, *cel.EvalDetails, error) {
	return p.Program.ContextEval(
		ctx,
		input,
	)
}

func (p CelProgram) Eval(
	ctx context.Context,
	input any,
) (map[string]any, error) {
	rval, _, e := p.EvalRaw(ctx, input)
	if nil != e {
		return nil, e
	}

	return Value{rval}.ToMap()
}

type Value struct{ ref.Val }

// Any tries to convert the value to a map[string]any{}.
func (v Value) Any() (any, error) {
	return v.Val.ConvertToNative(
		reflect.TypeOf(map[string]any{}),
	)
}

func (v Value) ToMap() (map[string]any, error) {
	aval, e := v.Any()
	if nil != e {
		return nil, fmt.Errorf("%w: %w", ErrUnexpectedType, e)
	}

	switch t := aval.(type) {
	case map[string]any:
		return t, nil
	default:
		return nil, fmt.Errorf("%w: %v", ErrUnexpectedType, t)
	}
}

func (p CelProgram) ToReporter() cc.ImportReporter {
	return func(
		ctx context.Context,
		ispec cc.ImportSpecDto,
	) cc.ImportReport {
		var imap map[string]any = ispec.ToMap()

		result, e := p.Eval(ctx, imap)
		if nil != e {
			return cc.ImportReport{
				Valid:  true,
				Error:  e,
				Report: cc.ReportDto{},
			}
		}

		raw := cc.RawReport(result)

		dto, err := raw.Dto()

		return cc.ImportReport{
			Valid:  true,
			Error:  err,
			Report: dto,
		}
	}
}

type CelEnv struct{ *cel.Env }

func (c CelEnv) Parse(cel string) (*cel.Ast, error) {
	ast, issues := c.Env.Parse(cel)
	if nil != issues {
		var err error = issues.Err()
		if nil == err {
			return nil, fmt.Errorf("%w: %s", ErrUnexpectedIssueOnParse, issues.String())
		}
		return nil, fmt.Errorf("%w: %w", ErrParse, err)
	}

	if nil == ast {
		return nil, ErrInvalidAst
	}

	return ast, nil
}

func (c CelEnv) Program(checked CheckedAst) (CelProgram, error) {
	prog, e := c.Env.Program(checked.Ast)
	if nil != e {
		return CelProgram{}, fmt.Errorf("%w: %w", ErrProgram, e)
	}
	return CelProgram{prog}, nil
}

type CheckedAst struct{ *cel.Ast }

type CelAst struct{ *cel.Ast }

func (a CelAst) IntoChecked(env *cel.Env) (CheckedAst, error) {
	neo, issues := env.Check(a.Ast)
	if nil != issues {
		var err error = issues.Err()
		if nil == err {
			return CheckedAst{}, fmt.Errorf("%w: %s", ErrUnexpectedIssue, issues.String())
		}
		return CheckedAst{}, fmt.Errorf("%w: %w", ErrCheck, err)
	}

	if nil == neo {
		return CheckedAst{}, ErrInvalidAst
	}

	return CheckedAst{neo}, nil
}

type Config struct{ Opts []cel.EnvOption }

func (c Config) ToEnv() (*cel.Env, error) {
	var opts []cel.EnvOption = c.Opts

	opts = append(opts, cel.Variable("doc_pos", cel.IntType))
	opts = append(opts, cel.Variable("doc_txt", cel.StringType))

	opts = append(opts, cel.Variable("name_pos", cel.IntType))
	opts = append(opts, cel.Variable("name_txt", cel.StringType))

	opts = append(opts, cel.Variable("path_pos", cel.IntType))
	opts = append(opts, cel.Variable("path_typ", cel.StringType))
	opts = append(opts, cel.Variable("path_txt", cel.StringType))

	opts = append(opts, cel.Variable("comment_pos", cel.IntType))
	opts = append(opts, cel.Variable("comment_txt", cel.StringType))

	env, err := cel.NewEnv(
		opts...,
	)
	if nil != err {
		return nil, fmt.Errorf("%w: %w", ErrEnv, err)
	}

	return env, nil
}

//nolint:gochecknoglobals
var ConfigEmpty Config
