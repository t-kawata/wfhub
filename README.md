# wfhub

wfhub は、Go言語で実装された軽量かつ拡張可能なワークフローエンジンです。
JSON形式で定義されたDAG（有向非巡回グラフ）に基づき、データの変換、外部サービスへの送信、条件分岐などの処理を自動化します。

## 特徴

*   **プラグインアーキテクチャ**: 処理ノードはプラグインとして実装されており、容易に拡張可能です。
*   **DAG実行**: 依存関係に基づき、可能な限り並列にノードを実行します。
*   **型安全性**: 入出力データのバリデーションを備えています。
*   **REST API**: ワークフローの登録、実行、結果取得をHTTP経由で行えます。
*   **永続化**: MySQLを使用してワークフロー定義と実行履歴を保存します。

## クイックスタート

### 前提条件

*   Go 1.25 以上
*   MySQL 8.0 以上
*   Make

### ビルド方法

プロジェクトのルートディレクトリで以下のコマンドを実行します。

```bash
# 現在のOS/アーキテクチャ向けにビルド
make build

# Linux (amd64) 向けにビルド
make build-linux-amd64
```

ビルドが成功すると、`./dist` ディレクトリにバイナリ（例: `wfhub-0.0.1`）が生成されます。

### 起動方法

1.  MySQLデータベースを準備し、データベース（例: `workflow_engine`）を作成します。
2.  環境変数を設定してサーバーを起動します。

```bash
export MYSQL_HOST=localhost
export MYSQL_PORT=3306
export MYSQL_USER=root
export MYSQL_PASSWORD=password
export MYSQL_DATABASE=workflow_engine
export PORT=8080

# ビルドしたバイナリを実行
./dist/wfhub-0.0.1
```

初回起動時に、必要なテーブルが自動的に作成されます。

## 使い方

### 1. ワークフローの定義

ワークフローはJSON形式で定義します。以下は、データを変換してSlackに通知する例です。

```json
{
  "id": "notify-slack-workflow",
  "name": "データ変換してSlack通知",
  "description": "入力データを整形してSlackに送信します",
  "nodes": [
    {
      "id": "transform_data",
      "plugin_id": "transform.jsonmap",
      "config": {
        "mapping": {
          "user_name": "name",
          "alert_msg": "message"
        }
      }
    },
    {
      "id": "send_slack",
      "plugin_id": "sender.slack",
      "config": {
        "webhook_url": "https://hooks.slack.com/services/YOUR/WEBHOOK/URL"
      }
    }
  ],
  "edges": [
    {
      "from": "transform_data",
      "to": "send_slack"
    }
  ]
}
```

*   **id**: ワークフローの一意なID。
*   **nodes**: 処理ステップのリスト。
    *   **id**: ノードの一意なID。
    *   **plugin_id**: 使用するプラグインのID（後述）。
    *   **config**: プラグイン固有の設定（静的な値）。
*   **edges**: ノード間の依存関係。`from` の出力が `to` の入力になります。

### 2. ワークフローの登録

作成したJSONをAPIにPOSTして登録します。

```bash
curl -X POST http://localhost:8080/api/workflows \
  -H "Content-Type: application/json" \
  -d @workflow.json
```

### 3. ワークフローの実行

登録したワークフローIDを指定して実行します。`payload` に初期入力データを渡します。

```bash
curl -X POST http://localhost:8080/api/workflows/notify-slack-workflow/execute \
  -H "Content-Type: application/json" \
  -d '{
    "payload": {
      "data": {
        "user_name": "Taro",
        "alert_msg": "Something happened!"
      }
    }
  }'
```

レスポンスとして `execution_id` が返されます。

### 4. 実行結果の確認

`execution_id` を使用して結果を確認します。

```bash
curl -X GET http://localhost:8080/api/executions/<execution_id>
```

## 利用可能なプラグイン

現在、以下のプラグインが組み込まれています。

### 1. データ変換 (`transform.jsonmap`)

入力データのフィールド名をマッピングルールに従って変更します。

*   **入力データ**:
    *   `mapping` (map[string]string): 旧キー -> 新キーのマッピング（Configで指定推奨）。
    *   `data` (map[string]any): 変換対象のデータ（前のノードからの出力など）。
*   **出力データ**:
    *   `result` (map[string]any): 変換後のデータ。

### 2. Slack送信 (`sender.slack`)

SlackのWebhook URLにメッセージを送信します。

*   **入力データ**:
    *   `webhook_url` (string): SlackのWebhook URL。
    *   `text` (string): 送信するメッセージ本文。
*   **出力データ**:
    *   `status` (string): 送信ステータス（"sent"）。

### 3. Webhook送信 (`sender.webhook`)

任意のURLにHTTPリクエストを送信します。

*   **入力データ**:
    *   `url` (string): 送信先URL。
    *   `method` (string): HTTPメソッド（GET, POST, etc.）。
    *   `headers` (map[string]string, optional): HTTPヘッダー。
    *   `body` (any, optional): リクエストボディ（JSONとして送信されます）。
*   **出力データ**:
    *   `status_code` (int): HTTPステータスコード。
    *   `status` (string): 実行ステータス。

### 4. 条件分岐 (`control.conditional`)

条件に基づいて、異なるデータを出力します。後続のノードで条件に応じた処理を行うために使用します。

*   **入力データ**:
    *   `condition` (bool): 評価する条件（true/false）。
    *   `true_output` (any): trueの場合に出力するデータ。
    *   `false_output` (any): falseの場合に出力するデータ。
*   **出力データ**:
    *   `result` (any): 選択された出力データ。

## API リファレンス

| メソッド | エンドポイント | 説明 |
| --- | --- | --- |
| POST | `/api/workflows` | ワークフローを新規登録します。 |
| GET | `/api/workflows` | 登録済みワークフローの一覧を取得します。 |
| GET | `/api/workflows/:id` | 指定したIDのワークフロー詳細を取得します。 |
| POST | `/api/workflows/:id/execute` | ワークフローを実行します。 |
| GET | `/api/executions/:id` | 実行結果と各ノードの出力を取得します。 |
| GET | `/api/plugins` | 利用可能なプラグインの一覧を取得します。 |

## プラグイン開発ガイド

新しいプラグインを追加するには、以下の手順に従います。

1.  `src/plugins/<category>/<name>.go` を作成します。
2.  `init()` 関数内で `plugin.Register` を呼び出してプラグインを登録します。
3.  入力・出力用の構造体を定義し、`zog` タグでバリデーションルールを記述します（現在はファクトリ関数を使用）。
4.  ハンドラ関数 `func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error)` を実装します。
5.  `src/main.go` の import ブロックに新しいプラグインのパッケージを追加して、ビルド時にリンクされるようにします。

例:
```go
package myplugin

import (
    "context"
    "github.com/t-kawata/wfhub/pkg/plugin"
    z "github.com/Oudwins/zog"
)

type MyInput struct {
    Message string `zog:"message"`
}

type MyOutput struct {
    Reply string `zog:"reply"`
}

func init() {
    // スキーマ定義と登録
    plugin.Register(&plugin.Plugin{
        ID: "my.plugin",
        // ... schema definitions ...
        InputFactory: func() interface{} { return &MyInput{} },
        OutputFactory: func() interface{} { return &MyOutput{} },
        Handler: handle,
    })
}

func handle(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
    // 処理の実装
    return map[string]interface{}{"reply": "hello"}, nil
}
```
