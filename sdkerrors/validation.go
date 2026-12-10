package sdkerrors

// FieldValidation 标识被拒绝的配置字段，但不保留其提交的数值
type FieldValidation struct {
	// Field 标识有界配置字段路径
	Field string `json:"field"`
	// Minimum 当约束有界限时，给出包含最小值
	Minimum *int64 `json:"minimum,omitempty"`
	// Maximum 当约束有界限时，给出包含性的最大值
	Maximum *int64 `json:"maximum,omitempty"`
	// Unit 确定数字、字符、字节或项目的范围
	Unit string `json:"unit,omitempty"`
}
