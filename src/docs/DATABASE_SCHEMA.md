# データベーススキーマ

wfhub は MySQL を使用してデータを永続化します。
GORM の AutoMigrate 機能により、アプリケーション起動時にスキーマが自動的に管理されます。

## ER図

```mermaid
erDiagram
    workflows ||--o{ executions : has
    executions ||--o{ node_results : contains

    workflows {
        string id PK
        string name
        string description
        json nodes_json
        json edges_json
        timestamp created_at
        timestamp updated_at
    }

    executions {
        string execution_id PK
        string workflow_id FK
        string status
        timestamp started_at
        timestamp completed_at
        text error
        timestamp created_at
    }

    node_results {
        bigint id PK
        string execution_id FK
        string node_id
        string plugin_id
        json input_json
        json output_json
        text error
        bigint duration_ms
        timestamp created_at
    }
```

## テーブル定義

### 1. workflows

ワークフロー定義を格納します。

| カラム名 | 型 | 説明 |
| --- | --- | --- |
| `id` | VARCHAR(255) | プライマリキー。ワークフローID。 |
| `name` | VARCHAR(255) | ワークフロー名。 |
| `description` | TEXT | 説明。 |
| `nodes_json` | JSON | ノード定義のJSON配列。 |
| `edges_json` | JSON | エッジ定義のJSON配列。 |
| `created_at` | DATETIME | 作成日時。 |
| `updated_at` | DATETIME | 更新日時。 |

### 2. executions

ワークフローの実行履歴を管理します。

| カラム名 | 型 | 説明 |
| --- | --- | --- |
| `execution_id` | VARCHAR(255) | プライマリキー。実行ID。 |
| `workflow_id` | VARCHAR(255) | 外部キー（workflows.id）。 |
| `status` | VARCHAR(50) | 実行ステータス（running, completed, failed）。 |
| `started_at` | DATETIME | 開始日時。 |
| `completed_at` | DATETIME | 完了日時（NULL許容）。 |
| `error` | TEXT | エラーメッセージ（失敗時）。 |
| `created_at` | DATETIME | レコード作成日時。 |

### 3. node_results

各ノードの実行結果を詳細に記録します。

| カラム名 | 型 | 説明 |
| --- | --- | --- |
| `id` | BIGINT | プライマリキー（自動採番）。 |
| `execution_id` | VARCHAR(255) | 外部キー（executions.execution_id）。 |
| `node_id` | VARCHAR(255) | ノードID。 |
| `plugin_id` | VARCHAR(255) | 使用されたプラグインID。 |
| `input_json` | JSON | 入力データ。 |
| `output_json` | JSON | 出力データ。 |
| `error` | TEXT | エラーメッセージ（失敗時）。 |
| `duration_ms` | BIGINT | 実行時間（ミリ秒）。 |
| `created_at` | DATETIME | レコード作成日時。 |

## インデックス戦略

- `executions(workflow_id)`: ワークフローごとの実行履歴検索を高速化。
- `executions(started_at)`: 日付によるソートやフィルタリングを高速化。
- `executions(status)`: ステータスによるフィルタリングを高速化。
- `node_results(execution_id)`: 実行IDに紐づくノード結果の取得を高速化。
- `node_results(node_id)`: 特定ノードの統計情報取得などに利用。
