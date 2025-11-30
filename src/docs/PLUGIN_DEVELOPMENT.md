# プラグイン開発ガイド

wfhub はプラグインアーキテクチャを採用しており、新しい機能を簡単に追加できます。
このガイドでは、新規プラグインの開発手順を説明します。

## プラグインの構造

プラグインは `src/plugins/<category>/<name>.go` に配置することを推奨します。
各プラグインは以下の要素で構成されます。

1.  **入力・出力構造体**: データの型定義とバリデーションルール。
2.  **Handler関数**: 実際の処理ロジック。
3.  **init関数**: プラグインの登録処理。

## 実装ステップ

### 1. パッケージの作成

適切なカテゴリ（例: `transform`, `sender`, `control`）のディレクトリに新しいGoファイルを作成します。

```go
package mycategory

import (
    "context"
    "fmt"
    
    "github.com/t-kawata/wfhub/pkg/plugin"
    z "github.com/Oudwins/zog"
)
```

### 2. 入出力構造体の定義

`zog` タグを使用して、フィールドのバリデーションルールを定義します。
※ 現在の実装では、`zog` による構造体パースの制限のため、ファクトリ関数経由で構造体インスタンスを提供し、Handler内で手動でキャストする場合もありますが、基本的には以下のように定義します。

```go
type MyPluginInput struct {
    TargetURL string `zog:"target_url"`
    RetryCount int   `zog:"retry_count"`
}

type MyPluginOutput struct {
    Success bool   `zog:"success"`
    Message string `zog:"message"`
}
```

### 3. Handler関数の実装

`context.Context` と `map[string]interface{}` を受け取り、処理結果を返す関数を実装します。

```go
func handleMyPlugin(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
    // 入力データの取得（型アサーションが必要）
    url, ok := input["target_url"].(string)
    if !ok {
        return nil, fmt.Errorf("target_url is required")
    }
    
    // ... 処理ロジック ...
    
    return map[string]interface{}{
        "success": true,
        "message": "Processed " + url,
    }, nil
}
```

### 4. プラグインの登録

`init()` 関数内で `plugin.Register` を呼び出します。

```go
func init() {
    // 入力スキーマ定義
    inputSchema := z.Struct(z.Schema{
        "target_url": z.String().Required().Desc("Target API URL"),
        "retry_count": z.Int().Min(0).Default(3),
    })

    // 出力スキーマ定義
    outputSchema := z.Struct(z.Schema{
        "success": z.Bool(),
        "message": z.String(),
    })

    plugin.Register(&plugin.Plugin{
        ID:            "mycategory.myplugin",
        Description:   "My custom plugin description",
        InputSchema:   inputSchema,
        OutputSchema:  outputSchema,
        InputFactory:  func() interface{} { return &MyPluginInput{} },
        OutputFactory: func() interface{} { return &MyPluginOutput{} },
        Handler:       handleMyPlugin,
    })
}
```

### 5. アプリケーションへの組み込み

`src/main.go` の import ブロックに、新しいプラグインのパッケージを追加します。
これにより、`init()` 関数が実行され、プラグインがレジストリに登録されます。

```go
import (
    // ...
    _ "github.com/t-kawata/wfhub/plugins/mycategory"
)
```

## テスト

プラグインの単体テストを作成することを推奨します。
標準の `testing` パッケージを使用して、Handler関数の動作を検証してください。

```go
func TestHandleMyPlugin(t *testing.T) {
    input := map[string]interface{}{
        "target_url": "http://example.com",
    }
    
    result, err := handleMyPlugin(context.Background(), input)
    
    if err != nil {
        t.Errorf("unexpected error: %v", err)
    }
    
    if result["success"] != true {
        t.Errorf("expected success to be true")
    }
}
```
