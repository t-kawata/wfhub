# アーキテクチャ

wfhub は、スケーラビリティと拡張性を重視したモジュラーなアーキテクチャを採用しています。

## システム構成図

```mermaid
graph TD
    Client[Client / External System] -->|REST API| API[API Server]
    API -->|Manage| Store[MySQL Store]
    API -->|Trigger| Executor[Workflow Executor]
    Executor -->|Load| Store
    Executor -->|Execute| Plugin[Plugin Registry]
    Plugin -->|Run| Plugins[Plugins (Slack, Webhook, etc.)]
    Store -->|Persist| DB[(MySQL Database)]
```

## コンポーネント説明

### 1. API Server (`pkg/api`)
- 外部システムとのインターフェースを提供します。
- Ginフレームワークを使用し、RESTful APIを実装しています。
- ワークフローの登録、実行トリガー、結果取得のリクエストを処理します。

### 2. Workflow Executor (`pkg/engine`)
- ワークフロー実行の中核を担うコンポーネントです。
- **DAG構築**: ワークフロー定義からDAG（有向非巡回グラフ）を構築し、依存関係を解決します。
- **トポロジカルソート**: ノードの実行順序を決定します。
- **並列実行**: 依存関係のないノードをGoroutineを使用して並列に実行します。
- **エラーハンドリング**: ノード実行時のエラーを捕捉し、実行ステータスを管理します。

### 3. Plugin System (`pkg/plugin`)
- 拡張機能を提供するための仕組みです。
- すべての処理ノードはプラグインとして実装されます。
- **Registry**: 利用可能なプラグインを管理します。
- **Schema Validation**: `zog` ライブラリを使用して、入出力データのバリデーションを行います。

### 4. Persistence Layer (`pkg/store`, `model`)
- データの永続化を担当します。
- **MySQLStore**: GORMを使用してMySQLデータベースへのアクセスを抽象化します。
- **Models**: データベースのテーブル構造を定義するGo構造体です。
- **AutoMigrate**: アプリケーション起動時にスキーマを自動的に更新します。

## データフロー

1.  **ワークフロー登録**: クライアントがJSON定義をPOST -> APIがStoreに保存。
2.  **実行トリガー**: クライアントが実行リクエストをPOST -> APIがExecutorを呼び出し。
3.  **実行開始**: ExecutorがDAGを構築し、初期ノードを実行キューに追加。
4.  **ノード実行**:
    - Executorがプラグインを検索。
    - 入力データをバリデーション。
    - プラグインのHandlerを実行。
    - 出力データをバリデーション。
5.  **結果保存**: 各ノードの実行結果をStoreに保存。
6.  **完了**: すべてのノードが完了するか、エラーが発生すると、実行ステータスを更新。

## 並列実行モデル

Executorは、完了したノードを監視し、依存関係が満たされた後続ノードを即座に実行キューに追加します。
Goの `sync.WaitGroup` と `channels` を使用して、スレッドセーフな並列実行を実現しています。
