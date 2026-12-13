package model

// ValidationError 表示用户输入的问题，例如金额为空、日期写错。
// 单独做一个类型，是为了让 HTTP 层能把它翻译成 400，
// 而数据库故障则翻译成 500。两种错误对用户的说法不一样。
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Invalid 构造一条校验错误。
func Invalid(message string) error {
	return &ValidationError{Message: message}
}
