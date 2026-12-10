package minibackend

// String 返回一个无凭据的业务后端描述
func (b *Backend) String() string { return "minibackend.Backend" }

// GoString 返回一个无凭据的 Go 表示形式
func (b *Backend) GoString() string { return b.String() }

// String 返回描述，不包括业务配置值
func (c Config) String() string { return "minibackend.Config" }

// GoString 返回不包含业务配置值的 Go 表示形式
func (c Config) GoString() string { return c.String() }
