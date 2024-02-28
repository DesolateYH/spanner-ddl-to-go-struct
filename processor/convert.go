package processor

import (
	"github.com/pkg/errors"
	"os"
	"regexp"
	"strings"
	"text/template"
)

const (
	noteFlag             = "--"
	leftParenthesisFlag  = "("
	rightParenthesisFlag = ")"
	lessThanFlag         = "<"
)

func convert(ddlStr string) error {
	spannerFields := strings.Split(ddlStr, ",")
	if len(spannerFields) == 0 {
		return errors.New("split ddl error")
	}
	tableName, err := getTableName(spannerFields[0])
	if err != nil {
		return err
	}
	spannerFields[0] = removeUnlessStrFromBeginDDL(spannerFields[0])
	spannerFields[len(spannerFields)-1] = removeUnlessStrFromEndDDL(spannerFields[len(spannerFields)-1])
	fields := mappingToFields(spannerFields)
	output(fields, tableName)
	return nil
}

func getTableName(spannerField string) (string, error) {
	toLowerSpannerField := strings.ToLower(spannerField)
	replaceWrap := strings.ReplaceAll(toLowerSpannerField, "\n", " ")

	s := strings.Split(replaceWrap, " ")

	matchRuleNum := 0
	for _, ss := range s {
		if ss == "create" {
			matchRuleNum++
			continue
		}
		if matchRuleNum == 1 {
			if ss == "" {
				continue
			}
			if ss == "table" {
				matchRuleNum++
				continue
			}
			matchRuleNum = 0
		}
		if matchRuleNum == 2 {
			if ss == "" {
				continue
			}
			return ss, nil
		}
	}
	return "", errors.WithStack(SpannerTableWasNotFoundError)
}

func output(fields []field, tableName string) {
	type rendererData struct {
		Fields    []field
		TableName string
	}

	r := rendererData{
		Fields:    fields,
		TableName: tableName,
	}

	// 定义模板字符串
	tmplStr := `type {{.TableName}} struct {
		{{range .Fields}}
		{{ .GoStructFieldName }} {{ .GoStructType }} ` + "`{{.GoStructTag}}`" + `
		{{end}}
	}`

	// 创建模板
	tmpl := template.Must(template.New("structTemplate").Parse(tmplStr))

	// 执行模板渲染，并将结果输出到标准输出
	err := tmpl.Execute(os.Stdout, r)
	if err != nil {
		panic(err)
	}
}

func ddlFieldTypeToGoType(ddlFieldType string) string {
	formattedDDLFieldType := formatDDlFieldType(ddlFieldType)
	switch formattedDDLFieldType {
	case "BOOL":
		return "types.Bool"
	case "STRING":
		return "types.String"
	case "TIMESTAMP":
		return "types.Datetime"
	case "INT":
		return "types.Int64"
	default:
		if strings.HasPrefix(ddlFieldType, "ARRAY") {
			arrayType, err := arrayTypeToGoType(ddlFieldType)
			if err != nil {
				return err.Error()
			}
			return arrayType
		}
		return ""
	}
}

func formatDDlFieldType(ddlFieldType string) string {
	upperDDLFieldType := strings.ToUpper(ddlFieldType)
	if i := strings.Index(upperDDLFieldType, leftParenthesisFlag); i > 0 {
		return upperDDLFieldType[:i]
	}
	if i := strings.Index(upperDDLFieldType, lessThanFlag); i > 0 {
		return upperDDLFieldType[:i]
	}
	return upperDDLFieldType
}

func arrayTypeToGoType(arrayType string) (string, error) {
	beginIndex := strings.Index(arrayType, lessThanFlag)
	endIndex := strings.Index(arrayType, leftParenthesisFlag)
	if beginIndex == -1 || endIndex == -1 {
		return "", errors.WithStack(OperatorWasNotFoundError)
	}
	fieldType := arrayType[beginIndex+1 : endIndex]
	switch fieldType {
	case "STRING":
		return "[]string", nil
	case "INT":
		return "[]int64", nil
	}
	return "", errors.WithStack(OperatorWasNotFoundError)
}

func mappingToFields(spannerFields []string) []field {
	fields := make([]field, 0, len(spannerFields))
	for _, spannerField := range spannerFields {
		spannerField = strings.ReplaceAll(spannerField, "\n", "")
		spannerField = trimStrBeginSpace(spannerField)
		s := strings.Split(spannerField, " ")

		var field field
		for _, ss := range s {
			if ss == "" {
				continue
			}
			if field.SpannerFieldName == "" {
				field.SpannerFieldName = ss
				continue
			}
			if field.SpannerFieldType == "" {
				field.SpannerFieldType = ss
				goStructType := ddlFieldTypeToGoType(field.SpannerFieldType)
				field.GoStructType = goStructType
				field.GoStructTag = "spanner:\"" + field.SpannerFieldName + "\""
				field.GoStructFieldName = convertToCamelCase(field.SpannerFieldName)
				fields = append(fields, field)
				break
			}
		}
	}
	return fields
}

func convertToCamelCase(underscoreName string) string {
	// 将下划线替换为空格
	spaceName := strings.ReplaceAll(underscoreName, "_", " ")

	// 使用正则表达式匹配空格分隔的单词，并将每个单词的首字母大写
	words := regexp.MustCompile(`\s+`).Split(spaceName, -1)
	for i := 0; i < len(words); i++ {
		words[i] = strings.Title(words[i])
	}

	// 将单词连接起来，并将第一个单词的首字母小写
	camelName := strings.Join(words, "")

	return camelName
}

func removeUnlessStrFromBeginDDL(str string) string {
	i := strings.Index(str, leftParenthesisFlag)
	return str[i+1:]
}

func removeUnlessStrFromEndDDL(str string) string {
	i := strings.LastIndex(str, rightParenthesisFlag)
	if i == -1 {
		return str
	}
	return str[:i]
}

func removeNote(strSlice []string) []string {
	results := make([]string, 0, len(strSlice))
	for _, s := range strSlice {
		trimSpaceStr := trimStrBeginSpace(s)
		if !strings.HasPrefix(trimSpaceStr, noteFlag) {
			results = append(results, s)
		}
	}
	return results
}

func trimStrBeginSpace(str string) string {
	return strings.TrimLeftFunc(str, func(r rune) bool {
		return r == ' '
	})
}
