package analyzer

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// основной экземпляр анализатора loglint
var Analyzer = &analysis.Analyzer{
	Name:     "loglint",
	Doc:      "checks log messages",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

// методы log/slog со строковым сообщением
var slogMethods = map[string]bool{
	"Debug":        true,
	"Info":         true,
	"Warn":         true,
	"Error":        true,
	"Log":          true,
	"DebugContext": true,
	"InfoContext":  true,
	"WarnContext":  true,
	"ErrorContext": true,
}

// методы go.uber.org/zap со строковым сообщением
var zapMethods = map[string]bool{
	"Debug":  true,
	"Info":   true,
	"Warn":   true,
	"Error":  true,
	"DPanic": true,
	"Panic":  true,
	"Fatal":  true,
}

// методы zap sugaredlogger со строковым сообщением
var zapSugarMethods = map[string]bool{
	"Debugf":   true,
	"Infof":    true,
	"Warnf":    true,
	"Errorf":   true,
	"DPanicf":  true,
	"Panicf":   true,
	"Fatalf":   true,
	"Debugw":   true,
	"Infow":    true,
	"Warnw":    true,
	"Errorw":   true,
	"DPanicw":  true,
	"Panicw":   true,
	"Fatalw":   true,
	"Debugln":  true,
	"Infoln":   true,
	"Warnln":   true,
	"Errorln":  true,
	"DPanicln": true,
	"Panicln":  true,
	"Fatalln":  true,
}

// основной проход по ast и поиск вызовов логгеров
func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return
		}

		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return
		}

		methodName := sel.Sel.Name
		msgIdx := -1

		switch {
		case isSlogCall(pass, sel, methodName):
			msgIdx = getMsgIndex(methodName, true)
		case isZapCall(pass, sel, methodName):
			msgIdx = 0
		default:
			return
		}

		if msgIdx < 0 || msgIdx >= len(call.Args) {
			return
		}

		argExpr := call.Args[msgIdx]

		// проверка конкатенации с чувствительными переменными
		checkSensitiveConcat(pass, argExpr)

		// извлечение строкового литерала и запуск текстовых проверок
		msg, pos := extractStringLiteral(argExpr)
		if msg == "" {
			return
		}

		checkMessage(pass, pos, msg)
	})

	return nil, nil
}

// проверка конкатенации строки с чувствительными переменными
func checkSensitiveConcat(pass *analysis.Pass, expr ast.Expr) {
	binExpr, ok := expr.(*ast.BinaryExpr)
	if !ok || binExpr.Op != token.ADD {
		return
	}

	// проверка обеих сторон конкатенации
	checkSensitiveIdent(pass, binExpr.X, binExpr.Pos())
	checkSensitiveIdent(pass, binExpr.Y, binExpr.Pos())

	// рекурсивная проверка вложенной конкатенации
	checkSensitiveConcat(pass, binExpr.X)
	checkSensitiveConcat(pass, binExpr.Y)
}

// проверка идентификатора на чувствительное имя
func checkSensitiveIdent(pass *analysis.Pass, expr ast.Expr, pos token.Pos) {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return
	}

	name := strings.ToLower(ident.Name)
	for _, keyword := range getSensitiveVarPatterns() {
		if strings.Contains(name, keyword) {
			pass.Reportf(pos, "log message concatenates potentially sensitive variable %q", ident.Name)
			return
		}
	}
}

// проверка, является ли вызовом log/slog
func isSlogCall(pass *analysis.Pass, sel *ast.SelectorExpr, method string) bool {
	if !slogMethods[method] {
		return false
	}

	if ident, ok := sel.X.(*ast.Ident); ok {
		if ident.Obj == nil {
			for _, imp := range pass.Pkg.Imports() {
				if imp.Name() == ident.Name && imp.Path() == "log/slog" {
					return true
				}
			}
		}
	}

	return isSlogMethodCall(pass, sel)
}

// проверка вызова метода на *slog.Logger
func isSlogMethodCall(pass *analysis.Pass, sel *ast.SelectorExpr) bool {
	typ := pass.TypesInfo.TypeOf(sel.X)
	if typ == nil {
		return false
	}
	typeStr := typ.String()
	return strings.Contains(typeStr, "log/slog") && strings.Contains(typeStr, "Logger")
}

// проверка, является ли вызовом go.uber.org/zap
func isZapCall(pass *analysis.Pass, sel *ast.SelectorExpr, method string) bool {
	if !zapMethods[method] && !zapSugarMethods[method] {
		return false
	}

	typ := pass.TypesInfo.TypeOf(sel.X)
	if typ == nil {
		return false
	}
	typeStr := typ.String()
	return strings.Contains(typeStr, "go.uber.org/zap")
}

// получение индекса аргумента сообщения для slog
func getMsgIndex(method string, isSlog bool) int {
	if !isSlog {
		return 0
	}
	if strings.HasSuffix(method, "Context") {
		return 1
	}
	if method == "Log" {
		return 1
	}
	return 0
}

// извлечение строкового значения из ast-выражения
func extractStringLiteral(expr ast.Expr) (string, token.Pos) {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			val, err := strconv.Unquote(e.Value)
			if err != nil {
				return "", token.NoPos
			}
			return val, e.Pos()
		}
	case *ast.BinaryExpr:
		if e.Op == token.ADD {
			left, lpos := extractStringLiteral(e.X)
			right, _ := extractStringLiteral(e.Y)
			if left != "" || right != "" {
				pos := lpos
				if pos == token.NoPos {
					pos = e.Pos()
				}
				return left + right, pos
			}
		}
	}
	return "", token.NoPos
}
