package service

// FormatYAML 校验 YAML 语法并按两空格缩进规范化输出，保留原有注释。
func FormatYAML(src string) (string, error) {
	doc, err := parseDocument(src)
	if err != nil {
		return "", err
	}
	return marshalRoot(doc)
}
