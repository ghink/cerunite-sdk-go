package api

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// TestCreationResultCarriesSharedModel 将创建结果解码为它所扩展的共享应用模型
func TestCreationResultCarriesSharedModel(t *testing.T) {
	var created PostAdminClientsResponse
	raw := `{"client_id":"application","name":"Example","redirect_uris":["https://app.example/callback"],"client_secret":"issued-once"}`

	if err := json.Unmarshal([]byte(raw), &created); err != nil {
		t.Fatal(err)
	}

	var application Application = created.Application

	if application.ClientID != "application" || created.Name != "Example" || len(application.RedirectURIs) != 1 {
		t.Fatal("creation result lost its shared model fields")
	}

	if created.ClientSecret == nil || *created.ClientSecret != "issued-once" {
		t.Fatal("creation result lost its issued secret")
	}

	encoded, err := json.Marshal(created)
	var fields map[string]json.RawMessage

	if err != nil || json.Unmarshal(encoded, &fields) != nil {
		t.Fatal("creation result could not be encoded", err)
	}

	if string(fields["client_id"]) != `"application"` || string(fields["client_secret"]) != `"issued-once"` {
		t.Fatal("creation result changed its wire form")
	}
}

// TestExtendedPageEntryCarriesSharedModel 在审核页面条目中公开共享的删除请求
func TestExtendedPageEntryCarriesSharedModel(t *testing.T) {
	var page GetAdminDeletionRequestsResponse
	raw := `{"items":[{"id":"request","uid":"abc123456789","status":"pending","display_name":"Owner","user_exists":true}],"total":1}`

	if err := json.Unmarshal([]byte(raw), &page); err != nil || len(page.Items) != 1 {
		t.Fatal("review page was not decoded", err)
	}

	var entry GetAdminDeletionRequestsResponseItem = page.Items[0]
	var request AccountDeletionRequest = entry.AccountDeletionRequest

	if request.Status != "pending" || entry.DisplayName != "Owner" || !entry.UserExists {
		t.Fatal("review page entry lost its shared model or own fields")
	}
}

// TestIdenticalStructuresShareOneType 保持结构相同的结果和可以互相分配的载荷
func TestIdenticalStructuresShareOneType(t *testing.T) {
	created := PostAccountPersonalTokensResponse{Token: "issued-once"}
	var rotated PostAccountPersonalTokensByIDRotateResponse = created
	var reloaded PostAdminSigningKeysReloadResponse = GetAdminSigningKeysResponse{Keys: []GetAdminSigningKeysResponseKeysItem{{Active: true}}}
	var reset PostAuthResetBody = PostAuthRegisterBody{Password: "replacement"}

	if rotated.Token != "issued-once" || len(reloaded.Keys) != 1 || reset.Password != "replacement" {
		t.Fatal("shared structures lost their values")
	}

	input := PostAuthLoginInput{Body: PostAuthLoginBody{Identifier: "user@example.test", Password: "fixture"}}

	if input.Body.Identifier == "" {
		t.Fatal("named request body could not be constructed")
	}
}

// TestGeneratedStructuresAreNamed 在生成的声明中拒绝匿名结构
func TestGeneratedStructuresAreNamed(t *testing.T) {
	for _, name := range []string{"models.go", "bindings.go", "operations.go"} {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)

		if err != nil {
			t.Fatal(err)
		}

		named := map[*ast.StructType]bool{}
		ast.Inspect(file, func(node ast.Node) bool {
			if specification, ok := node.(*ast.TypeSpec); ok {
				if structure, ok := specification.Type.(*ast.StructType); ok && !specification.Assign.IsValid() {
					named[structure] = true
				}
			}

			if structure, ok := node.(*ast.StructType); ok && !named[structure] {
				t.Error("anonymous structure in generated file", name)
			}

			return true
		})
	}
}

// TestGeneratedTypesFormatWithoutValues 要求对每个生成的类型使用无值的格式化方法
func TestGeneratedTypesFormatWithoutValues(t *testing.T) {
	declared, formatted := map[string]bool{}, map[string]int{}

	for _, name := range []string{"models.go", "bindings.go"} {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)

		if err != nil {
			t.Fatal(err)
		}

		for _, declaration := range file.Decls {
			collectFormatting(declaration, declared, formatted)
		}
	}

	for name := range declared {
		if formatted[name] != 2 {
			t.Error("generated type lacks value-free formatting", name)
		}
	}

	if len(declared) < 100 {
		t.Fatal("generated types were not inspected", len(declared))
	}
}

// collectFormatting 记录定义类型以及在它们上声明的格式化方法
func collectFormatting(declaration ast.Decl, declared map[string]bool, formatted map[string]int) {
	switch value := declaration.(type) {
	case *ast.GenDecl:
		for _, specification := range value.Specs {
			if item, ok := specification.(*ast.TypeSpec); ok && !item.Assign.IsValid() {
				declared[item.Name.Name] = true
			}
		}
	case *ast.FuncDecl:
		if value.Recv == nil || value.Name.Name != "String" && value.Name.Name != "GoString" {
			return
		}

		receiver := value.Recv.List[0].Type

		if generic, ok := receiver.(*ast.IndexExpr); ok {
			receiver = generic.X
		}

		if name, ok := receiver.(*ast.Ident); ok {
			formatted[name.Name]++
		}
	}
}

// TestEncodersAreNeverEmbedded 防止自定义编码器替换嵌入其类型的结构的编码
func TestEncodersAreNeverEmbedded(t *testing.T) {
	encoders, embedded := map[string]bool{}, map[string]bool{}

	for _, name := range []string{"models.go", "bindings.go"} {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)

		if err != nil {
			t.Fatal(err)
		}

		ast.Inspect(file, func(node ast.Node) bool {
			switch value := node.(type) {
			case *ast.FuncDecl:
				if receiver, ok := receiverName(value); ok && value.Name.Name == "MarshalJSON" {
					encoders[receiver] = true
				}
			case *ast.Field:
				if identifier, ok := value.Type.(*ast.Ident); ok && len(value.Names) == 0 {
					embedded[identifier.Name] = true
				}
			}

			return true
		})
	}

	for name := range encoders {
		if embedded[name] {
			t.Error("type with a custom encoder is embedded", name)
		}
	}

	if len(encoders) == 0 || len(embedded) == 0 {
		t.Fatal("generated encoders or embedded models were not inspected")
	}
}

// receiverName 返回方法声明中的接收者类型名称
func receiverName(declaration *ast.FuncDecl) (string, bool) {
	if declaration.Recv == nil || len(declaration.Recv.List) != 1 {
		return "", false
	}

	identifier, ok := declaration.Recv.List[0].Type.(*ast.Ident)

	if !ok {
		return "", false
	}

	return identifier.Name, true
}
