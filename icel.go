package icel

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"io"
	"iter"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var (
	ErrInvalidOk       = errors.New("invalid RawOk value - expected bool")
	ErrInvalidPos      = errors.New("invalid RawPos value - expected int")
	ErrInvalidEnd      = errors.New("invalid RawEnd value - expected int")
	ErrInvalidCategory = errors.New("invalid RawCategory value - expected string")
	ErrInvalidMessage  = errors.New("invalid RawMessage value - expected string")
	ErrInvalidURL      = errors.New("invalid RawURL value - expected string")

	ErrInvalidReport = errors.New("invalid report")

	ErrMissingOk       = fmt.Errorf("%w: ok missing", ErrInvalidReport)
	ErrMissingPos      = fmt.Errorf("%w: pos missing", ErrInvalidReport)
	ErrMissingEnd      = fmt.Errorf("%w: end missing", ErrInvalidReport)
	ErrMissingCategory = fmt.Errorf("%w: category missing", ErrInvalidReport)
	ErrMissingMessage  = fmt.Errorf("%w: message missing", ErrInvalidReport)
	ErrMissingURL      = fmt.Errorf("%w: url missing", ErrInvalidReport)
)

type RawToken struct{ token.Token }

func (t RawToken) String() string {
	return t.Token.String()
}

type CommentDto struct {
	Slash int    `json:"slash"`
	Text  string `json:"text"`
}

type CommentGroupDto struct {
	Pos  int    `json:"pos"`
	Text string `json:"text"`
}

type IdentDto struct {
	NamePos int    `json:"name_pos"`
	Name    string `json:"name"`
}

type PositionDto struct {
	Filename string `json:"filename"`
	Offset   int    `json:"offset"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
}

type RawPosition token.Position

func (r RawPosition) Dto() PositionDto {
	return PositionDto(r)
}

type BasicLitDto struct {
	ValuePos int    `json:"value_pos"`
	Kind     string `json:"kind"`
	Value    string `json:"value"`
}

type ImportSpecDto struct {
	Doc     CommentGroupDto `json:"doc"`
	Name    IdentDto        `json:"name"`
	Path    BasicLitDto     `json:"path"`
	Comment CommentGroupDto `json:"comment"`
}

// ToMap converts this dto to a map[string]any.
//
// Map contents:
//   - doc_pos
//   - doc_txt
//   - name_pos
//   - name_txt
//   - path_pos
//   - path_typ
//   - path_txt
//   - comment_pos
//   - comment_txt
func (i ImportSpecDto) ToMap() map[string]any {
	return map[string]any{
		"doc_pos": i.Doc.Pos,
		"doc_txt": i.Doc.Text,

		"name_pos": i.Name.NamePos,
		"name_txt": i.Name.Name,

		"path_pos": i.Path.ValuePos,
		"path_typ": i.Path.Kind,
		"path_txt": i.Path.Value,

		"comment_pos": i.Comment.Pos,
		"comment_txt": i.Comment.Text,
	}
}

type RawComment struct{ *ast.Comment }

func (c RawComment) Text() string {
	if nil == c.Comment {
		return ""
	}

	return c.Comment.Text
}

func (c RawComment) Slash() int {
	if nil == c.Comment {
		return 0
	}

	return int(c.Comment.Slash)
}

func (c RawComment) Dto() CommentDto {
	return CommentDto{
		Slash: c.Slash(),
		Text:  c.Text(),
	}
}

type RawCommentGroup struct{ *ast.CommentGroup }

func (g RawCommentGroup) Text() string {
	if g.CommentGroup == nil {
		return ""
	}
	return g.CommentGroup.Text()
}

func (g RawCommentGroup) List() []*ast.Comment {
	if nil == g.CommentGroup {
		return nil
	}
	return g.CommentGroup.List
}

type RawIdent struct{ *ast.Ident }

func (i RawIdent) Name() string {
	if i.Ident == nil {
		return ""
	}
	return i.Ident.Name
}

type RawBasicLit struct{ *ast.BasicLit }

func (b RawBasicLit) ValuePos() int {
	if b.BasicLit == nil {
		return 0
	}
	return int(b.BasicLit.ValuePos)
}

func (b RawBasicLit) Kind() string {
	if b.BasicLit == nil {
		return ""
	}
	return b.BasicLit.Kind.String()
}

func (b RawBasicLit) Value() string {
	if b.BasicLit == nil {
		return ""
	}
	return b.BasicLit.Value
}

type RawImportSpec struct{ *ast.ImportSpec }

func (i RawImportSpec) Doc() RawCommentGroup {
	if nil == i.ImportSpec {
		return RawCommentGroup{}
	}

	return RawCommentGroup{CommentGroup: i.ImportSpec.Doc}
}

func (i RawImportSpec) Name() RawIdent {
	if i.ImportSpec == nil {
		return RawIdent{}
	}
	return RawIdent{Ident: i.ImportSpec.Name}
}

func (i RawImportSpec) Path() RawBasicLit {
	if i.ImportSpec == nil {
		return RawBasicLit{}
	}
	return RawBasicLit{BasicLit: i.ImportSpec.Path}
}

func (i RawImportSpec) Comment() RawCommentGroup {
	if i.ImportSpec == nil {
		return RawCommentGroup{}
	}
	return RawCommentGroup{CommentGroup: i.ImportSpec.Comment}
}

func (i RawImportSpec) EndPos() int {
	if i.ImportSpec == nil {
		return 0
	}
	return int(i.ImportSpec.EndPos)
}

//nolint:gochecknoglobals
var ComGrpEmpty CommentGroupDto

func (g RawCommentGroup) Dto() CommentGroupDto {
	if g.CommentGroup == nil {
		return ComGrpEmpty
	}

	return CommentGroupDto{
		Pos:  int(g.CommentGroup.Pos()),
		Text: g.CommentGroup.Text(),
	}
}

func (g RawCommentGroup) String() string {
	if g.CommentGroup == nil {
		return ""
	}

	return g.CommentGroup.Text()
}

func (i RawIdent) Pos() int {
	return int(i.Ident.NamePos)
}

func (i RawIdent) Dto() IdentDto {
	if i.Ident == nil {
		return IdentDto{}
	}
	return IdentDto{
		NamePos: i.Pos(),
		Name:    i.Ident.Name,
	}
}

func (b RawBasicLit) Dto() BasicLitDto {
	if b.BasicLit == nil {
		return BasicLitDto{}
	}
	return BasicLitDto{
		ValuePos: int(b.BasicLit.ValuePos),
		Kind:     b.BasicLit.Kind.String(),
		Value:    strings.Trim(b.BasicLit.Value, `"`),
	}
}

func (i RawImportSpec) Dto() ImportSpecDto {
	if i.ImportSpec == nil {
		return ImportSpecDto{
			Doc:     ComGrpEmpty,
			Name:    IdentDto{},
			Path:    BasicLitDto{},
			Comment: ComGrpEmpty,
		}
	}

	return ImportSpecDto{
		Doc:     i.Doc().Dto(),
		Name:    i.Name().Dto(),
		Path:    i.Path().Dto(),
		Comment: i.Comment().Dto(),
	}
}

type RawFile struct{ *ast.File }

func (f RawFile) Imports() []*ast.ImportSpec {
	if nil == f.File {
		return nil
	}

	return f.File.Imports
}

type Iter[T any] iter.Seq[T]

func (i Iter[T]) Raw() iter.Seq[T] { return iter.Seq[T](i) }

func (i Iter[T]) Ok() iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for t := range i {
			if !yield(t, nil) {
				return
			}
		}
	}
}

func IterMap[T, U any](original Iter[T], mapper func(T) U) Iter[U] {
	return func(yield func(U) bool) {
		for item := range original {
			var mapd U = mapper(item)
			if !yield(mapd) {
				return
			}
		}
	}
}

type Iter2[T any, U any] iter.Seq2[T, U]

func (i Iter2[T, U]) Raw() iter.Seq2[T, U] {
	return iter.Seq2[T, U](i)
}

func (i Iter2[T, U]) Chain(other Iter2[T, U]) Iter2[T, U] {
	return func(yield func(T, U) bool) {
		for t, u := range i {
			if !yield(t, u) {
				return
			}
		}

		for t, u := range other {
			if !yield(t, u) {
				return
			}
		}
	}
}

func (i Iter2[T, U]) TakeWhile(checker func(T, U) bool) Iter2[T, U] {
	return func(yield func(T, U) bool) {
		for itemT, itemU := range i {
			var ok bool = checker(itemT, itemU)
			if !ok {
				return
			}

			if !yield(itemT, itemU) {
				return
			}
		}
	}
}

func IterMap2[T, U any](original Iter2[T, error], mapper func(T) (U, error)) Iter2[U, error] {
	return func(yield func(U, error) bool) {
		var empty U

		for item, err := range original {
			if nil != err {
				yield(empty, err)
				return
			}
			mapd, e := mapper(item)
			if !yield(mapd, e) {
				return
			}
		}
	}
}

type FileDto struct {
	Imports []ImportSpecDto `json:"imports"`
}

func (f RawFile) Dto() FileDto {
	return FileDto{
		Imports: slices.Collect(
			IterMap(
				Iter[*ast.ImportSpec](slices.Values(f.Imports())),
				func(original *ast.ImportSpec) ImportSpecDto {
					return RawImportSpec{original}.Dto()
				},
			).Raw(),
		),
	}
}

type RawPass struct{ *analysis.Pass }

func (p RawPass) Files() []*ast.File {
	if nil == p.Pass {
		return nil
	}

	return p.Pass.Files
}

type PassDto struct {
	Files []FileDto
}

func (p RawPass) Dto() PassDto {
	return PassDto{
		Files: slices.Collect(
			IterMap(
				Iter[*ast.File](slices.Values(p.Files())),
				func(original *ast.File) FileDto {
					return RawFile{original}.Dto()
				},
			).Raw(),
		),
	}
}

type RequestWriter struct{ io.Writer }

type TextEditDto struct {
	Pos     int    `json:"pos"`
	End     int    `json:"end"`
	NewText string `json:"new_text"`
}

func (t TextEditDto) ToEdit() analysis.TextEdit {
	return analysis.TextEdit{
		Pos:     token.Pos(t.Pos),
		End:     token.Pos(t.End),
		NewText: []byte(t.NewText),
	}
}

type SuggestedFixDto struct {
	Message   string        `json:"message"`
	TextEdits []TextEditDto `json:"text_edits"`
}

func (s SuggestedFixDto) ToFix() analysis.SuggestedFix {
	TextEdits := slices.Collect(
		IterMap(
			Iter[TextEditDto](slices.Values(s.TextEdits)),
			func(original TextEditDto) analysis.TextEdit {
				return original.ToEdit()
			},
		).Raw(),
	)
	return analysis.SuggestedFix{
		Message:   s.Message,
		TextEdits: TextEdits,
	}
}

type RelatedInfoDto struct {
	Pos     int    `json:"pos"`
	End     int    `json:"end"`
	Message string `json:"message"`
}

func (r RelatedInfoDto) ToRelated() analysis.RelatedInformation {
	return analysis.RelatedInformation{
		Pos:     token.Pos(r.Pos),
		End:     token.Pos(r.End),
		Message: r.Message,
	}
}

func (r ReportDto) ToDiagnostic() analysis.Diagnostic {
	SuggestedFixes := slices.Collect(
		IterMap(
			Iter[SuggestedFixDto](slices.Values(r.SuggestedFixes)),
			func(original SuggestedFixDto) analysis.SuggestedFix {
				return original.ToFix()
			},
		).Raw(),
	)

	Related := slices.Collect(
		IterMap(
			Iter[RelatedInfoDto](slices.Values(r.Related)),
			func(original RelatedInfoDto) analysis.RelatedInformation {
				return original.ToRelated()
			},
		).Raw(),
	)

	return analysis.Diagnostic{
		Pos:            token.Pos(r.Pos),
		End:            token.Pos(r.End),
		Category:       r.Category,
		Message:        r.Message,
		URL:            r.URL,
		SuggestedFixes: SuggestedFixes,
		Related:        Related,
	}
}

type Results struct{ Reports iter.Seq2[ReportDto, error] }

type ResultReader struct{ io.Reader }

type RawReporter func(
	context.Context,
	*analysis.Pass,
) iter.Seq2[analysis.Diagnostic, error]

type RawFileReporter func(
	context.Context,
	[]*ast.File,
) iter.Seq2[analysis.Diagnostic, error]

func (f RawFileReporter) ToRawReporter() RawReporter {
	return func(
		ctx context.Context,
		pass *analysis.Pass,
	) iter.Seq2[analysis.Diagnostic, error] {
		var files []*ast.File = RawPass{pass}.Files()
		return f(ctx, files)
	}
}

type FileReporter func(
	context.Context,
	[]FileDto,
) iter.Seq2[ReportDto, error]

func (f FileReporter) ToRaw() RawFileReporter {
	return func(
		ctx context.Context,
		files []*ast.File,
	) iter.Seq2[analysis.Diagnostic, error] {
		var dtos []FileDto = slices.Collect(
			IterMap(
				Iter[*ast.File](slices.Values(files)),
				func(original *ast.File) FileDto {
					return RawFile{original}.Dto()
				},
			).Raw(),
		)
		var reports iter.Seq2[ReportDto, error] = f(ctx, dtos)
		return IterMap2(
			Iter2[ReportDto, error](reports),
			func(original ReportDto) (analysis.Diagnostic, error) {
				return original.ToDiagnostic(), nil
			},
		).Raw()
	}
}

type ImportReport struct {
	// Ignore this report if this is false(e.g., unset)
	Valid bool

	Error error

	Report ReportDto
}

type ImportReporter func(context.Context, ImportSpecDto) ImportReport

func (i ImportReporter) ToFileReporter() FileReporter {
	return func(
		ctx context.Context,
		files []FileDto,
	) iter.Seq2[ReportDto, error] {
		return func(yield func(ReportDto, error) bool) {
			for _, file := range files {
				select {
				case <-ctx.Done():
					yield(ReportDto{}, ctx.Err())
					return
				default:
				}

				var imports []ImportSpecDto = file.Imports
				for _, imp := range imports {
					var irep ImportReport = i(ctx, imp)
					if !irep.Valid {
						continue
					}

					var report ReportDto = irep.Report
					var ok bool = report.Ok
					if ok {
						continue
					}

					if !yield(report, irep.Error) {
						return
					}
				}
			}
		}
	}
}

type ReportDto struct {
	Ok             bool              `json:"ok"`
	Pos            int               `json:"pos"`
	End            int               `json:"end"`
	Category       string            `json:"category"`
	Message        string            `json:"message"`
	URL            string            `json:"url"`
	SuggestedFixes []SuggestedFixDto `json:"suggested_fixes"`
	Related        []RelatedInfoDto  `json:"related"`
}

type RawReport map[string]any

func (r RawReport) Dto() (ReportDto, error) {
	ok, eok := r.OkBool() //nolint:varnamelen

	pos, epos := r.PosInt()
	end, eend := r.EndInt()

	category, ecat := r.CategoryStr()
	message, emsg := r.MessageStr()
	url, eurl := r.URLStr()

	return ReportDto{
			Ok:       ok,
			Pos:      pos,
			End:      end,
			Category: category,
			Message:  message,
			URL:      url,
		}, errors.Join(
			eok,
			epos,
			eend,
			ecat,
			emsg,
			eurl,
		)
}

type RawOk struct{ raw any }

func (o RawOk) Bool() (bool, error) {
	switch t := o.raw.(type) {
	case bool:
		return t, nil
	default:
		return false, ErrInvalidOk
	}
}

func (r RawReport) Ok() (RawOk, error) {
	ok, found := r["ok"]
	if !found {
		return RawOk{}, ErrMissingOk
	}

	return RawOk{ok}, nil
}

func (r RawReport) OkBool() (bool, error) {
	ok, err1 := r.Ok()
	b, err2 := ok.Bool()
	return b, errors.Join(err1, err2)
}

func (r RawReport) Pos() (RawPos, error) {
	pos, found := r["pos"]
	if !found {
		return RawPos{}, ErrMissingPos
	}

	return RawPos{pos}, nil
}

func (r RawReport) PosInt() (int, error) {
	pos, err1 := r.Pos()
	i, err2 := pos.Int()
	return i, errors.Join(err1, err2)
}

func (r RawReport) EndInt() (int, error) {
	end, err1 := r.End()
	i, err2 := end.Int()
	return i, errors.Join(err1, err2)
}

func (r RawReport) CategoryStr() (string, error) {
	cat, err1 := r.Category()
	s, err2 := cat.Str()
	return s, errors.Join(err1, err2)
}

func (r RawReport) MessageStr() (string, error) {
	msg, err1 := r.Message()
	s, err2 := msg.Str()
	return s, errors.Join(err1, err2)
}

func (r RawReport) URLStr() (string, error) {
	u, err1 := r.URL()
	s, err2 := u.Str()
	return s, errors.Join(err1, err2)
}

type RawPos struct{ raw any } // int
type RawEnd struct{ raw any } // int

type RawCategory struct{ raw any } // string
type RawMessage struct{ raw any }  // string
type RawURL struct{ raw any }      // string

func (p RawPos) Int() (int, error) {
	switch t := p.raw.(type) {
	case int:
		return t, nil
	case int64:
		return int(t), nil
	default:
		return 0, ErrInvalidPos
	}
}

func (e RawEnd) Int() (int, error) {
	switch val := e.raw.(type) {
	case int:
		return val, nil
	case int64:
		return int(val), nil
	default:
		return 0, fmt.Errorf("%w: %v", ErrInvalidEnd, val)
	}
}

func (c RawCategory) Str() (string, error) {
	switch v := c.raw.(type) {
	case string:
		return v, nil
	default:
		return "", ErrInvalidCategory
	}
}

func (m RawMessage) Str() (string, error) {
	switch v := m.raw.(type) {
	case string:
		return v, nil
	default:
		return "", ErrInvalidMessage
	}
}

func (u RawURL) Str() (string, error) {
	switch v := u.raw.(type) {
	case string:
		return v, nil
	default:
		return "", ErrInvalidURL
	}
}

func (r RawReport) End() (RawEnd, error) {
	end, ok := r["end"]
	if !ok {
		return RawEnd{}, ErrMissingEnd
	}
	return RawEnd{end}, nil
}

func (r RawReport) Category() (RawCategory, error) {
	cat, ok := r["category"]
	if !ok {
		return RawCategory{}, ErrMissingCategory
	}
	return RawCategory{cat}, nil
}

func (r RawReport) Message() (RawMessage, error) {
	msg, ok := r["message"]
	if !ok {
		return RawMessage{}, ErrMissingMessage
	}
	return RawMessage{msg}, nil
}

func (r RawReport) URL() (RawURL, error) {
	u, ok := r["url"]
	if !ok {
		return RawURL{}, ErrMissingURL
	}
	return RawURL{u}, nil
}
