# API リファレンス

wfhub の REST API エンドポイントの詳細仕様です。

## 基本情報

- ベースURL: `http://localhost:8080/api`
- コンテンツタイプ: `application/json`

## エンドポイント一覧

### 1. ワークフロー登録

新しいワークフロー定義を登録します。

- **URL**: `/workflows`
- **Method**: `POST`
- **Request Body**:

```json
{
  "id": "workflow-id",
  "name": "Workflow Name",
  "description": "Description",
  "nodes": [
    {
      "id": "node1",
      "plugin_id": "plugin.id",
      "config": {}
    }
  ],
  "edges": [
    {
      "from": "node1",
      "to": "node2"
    }
  ]
}
```

- **Response (201 Created)**:

```json
{
  "id": "workflow-id",
  "name": "Workflow Name",
  "message": "workflow registered successfully"
}
```

### 2. ワークフロー一覧取得

登録されているワークフローの一覧を取得します。

- **URL**: `/workflows`
- **Method**: `GET`
- **Response (200 OK)**:

```json
{
  "workflows": [
    {
      "id": "workflow-id",
      "name": "Workflow Name",
      "created_at": "2023-01-01T00:00:00Z"
    }
  ],
  "count": 1
}
```

### 3. ワークフロー詳細取得

指定されたIDのワークフロー詳細を取得します。

- **URL**: `/workflows/:id`
- **Method**: `GET`
- **Response (200 OK)**: ワークフロー定義オブジェクト（登録時と同じ構造）

### 4. ワークフロー実行

ワークフローを実行します。

- **URL**: `/workflows/:id/execute`
- **Method**: `POST`
- **Request Body**:

```json
{
  "payload": {
    "key": "value"
  }
}
```

- **Response (200 OK)**:

```json
{
  "execution_id": "exec-uuid",
  "workflow_id": "workflow-id",
  "status": "running"
}
```

### 5. 実行結果取得

実行結果と各ノードの出力を取得します。

- **URL**: `/executions/:id`
- **Method**: `GET`
- **Response (200 OK)**:

```json
{
  "execution_id": "exec-uuid",
  "status": "completed",
  "started_at": "...",
  "completed_at": "...",
  "node_results": {
    "node1": {
      "node_id": "node1",
      "plugin_id": "plugin.id",
      "status": "completed",
      "output": { ... },
      "duration": 100
    }
  }
}
```

### 6. プラグイン一覧取得

利用可能なプラグインの一覧を取得します。

- **URL**: `/plugins`
- **Method**: `GET`
- **Response (200 OK)**:

```json
{
  "plugins": [
    {
      "id": "plugin.id",
      "description": "Description",
      "has_input_schema": true,
      "has_output_schema": true
    }
  ],
  "count": 1
}
```

## エラーレスポンス

エラーが発生した場合、以下の形式でレスポンスが返されます。

```json
{
  "error": "エラーメッセージ概要",
  "details": "詳細なエラー内容（オプション）"
}
```

- **400 Bad Request**: リクエストボディが不正、または必須パラメータが欠落している場合。
- **404 Not Found**: 指定されたリソース（ワークフロー、実行ID）が見つからない場合。
- **500 Internal Server Error**: サーバー内部でエラーが発生した場合。
