# AI 実装指示文書：Go 製ワークフローエンジン完全実装ガイド（MySQL版）

## 目次
1. プロジェクト概要と要件定義
2. アーキテクチャ設計
3. ディレクトリ構造とファイル配置
4. コア実装：完全なコード
5. 階層的タスク定義（45チケット）
6. 実装順序と検証基準

***

## 1. プロジェクト概要と要件定義

### 1.1 プロジェクトの目的
開発者向けのコードファーストワークフローエンジンを構築します。n8nやZapierのような既存ツールとは異なり、以下の特徴を持ちます：

- **GUI不要**：すべての設定をJSON・Go コードで記述
- **コードファースト**：プラグインはGo関数として実装
- **型安全**：Zogスキーマによる入出力の静的検証
- **単一バイナリ配布**：プラグインを含む完全なサーバーを1ファイルで配布

### 1.2 機能要件

#### 必須機能
1. **Webhook受信**：外部アプリケーションからイベントを受信
2. **プラグインシステム**：処理ロジックを独立したモジュールとして実装
3. **DAGワークフロー**：JSON形式で複雑な処理フローを定義
4. **並列実行**：依存関係のないノードを並列処理
5. **外部連携**：Slack、Webhook、任意のHTTP APIへ送信

#### 非機能要件
1. **パフォーマンス**：10ノードのDAGを1秒以内に実行
2. **拡張性**：新規プラグインを10行以内のコードで追加可能
3. **信頼性**：プラグインエラーがシステム全体をクラッシュさせない
4. **保守性**：各プラグインが独立してテスト可能

### 1.3 技術スタック

#### 必須ライブラリ
```
github.com/gin-gonic/gin v1.10.0           # HTTPフレームワーク
github.com/Oudwins/zog v0.9.0              # スキーマバリデーション
github.com/heimdalr/dag v1.4.0             # DAG管理
github.com/gammazero/toposort v0.1.0       # トポロジカルソート
github.com/go-sql-driver/mysql v1.8.1      # MySQLドライバ
gorm.io/gorm v1.25.0                       # ORMライブラリ
gorm.io/driver/mysql v1.5.0                # GORMのMySQLドライバ
```

#### データベース
- **MySQL 8.0以上**：ワークフローと実行履歴の永続化
- **接続プール**：最大100接続、アイドル接続10
- **トランザクション**：ワークフロー実行結果の一貫性保証

#### Goバージョン
- Go 1.23以上（genericsとlog/slogを使用）

***

## 2. アーキテクチャ設計

### 2.1 システム構成図

```
┌─────────────┐
│ 外部アプリ   │
└──────┬──────┘
       │ HTTP POST /api/workflows/{id}/execute
       ↓
┌──────────────────────────────────────────┐
│        Gin HTTP Server                   │
│  ┌────────────────────────────────────┐  │
│  │  API Handlers (pkg/api)            │  │
│  │  - RegisterWorkflow                │  │
│  │  - ExecuteWorkflow                 │  │
│  │  - GetExecution                    │  │
│  └─────────────┬──────────────────────┘  │
└────────────────┼──────────────────────────┘
                 │
                 ↓
┌────────────────────────────────────────────┐
│      Workflow Executor (pkg/engine)        │
│  ┌──────────────────────────────────────┐  │
│  │ 1. BuildDAG (heimdalr/dag)           │  │
│  │ 2. TopologicalSort (toposort)        │  │
│  │ 3. Execute nodes in order            │  │
│  │    - Validate input (Zog)            │  │
│  │    - Call Handler                    │  │
│  │    - Validate output (Zog)           │  │
│  └──────────────────────────────────────┘  │
└────────────────┬───────────────────────────┘
                 │
                 ↓
┌────────────────────────────────────────────┐
│      Plugin Registry (pkg/plugin)          │
│  ┌──────────────────────────────────────┐  │
│  │  map[string]*Plugin                  │  │
│  │  - transform.jsonmap                 │  │
│  │  - sender.slack                      │  │
│  │  - sender.webhook                    │  │
│  │  - control.conditional               │  │
│  └──────────────────────────────────────┘  │
└────────────────────────────────────────────┘
                 │
                 ↓
┌────────────────────────────────────────────┐
│      MySQL Store (pkg/store)               │
│  ┌──────────────────────────────────────┐  │
│  │  GORM                                │  │
│  │  - workflows テーブル                 │  │
│  │  - executions テーブル                │  │
│  │  - node_results テーブル              │  │
│  └──────────────────────────────────────┘  │
└────────────────────────────────────────────┘
```

### 2.2 データフロー

```
Event (JSON) → DAG Node 1 (Input validation)
                    ↓
              Handler execution
                    ↓
              Output validation → Node 2 Input
                                      ↓
                                 Handler execution
                                      ↓
                                 Output validation → External API
                                      ↓
                                 MySQL Store (永続化)
```

### 2.3 コア型定義

すべての型は以下の原則に従います：
- **JSONタグ必須**：すべてのフィールドに`json`タグを付与
- **GORMタグ必須**：データベースモデルには`gorm`タグを付与
- **ドキュメント必須**：各型・フィールドにgodocコメントを記述
- **検証ロジック分離**：バリデーションはZogスキーマで行い、構造体には含めない

***

## 3. ディレクトリ構造とファイル配置

### 3.1 完全なディレクトリツリー

```
src/
├── go.mod
├── go.sum
├── main.go
├── README.md
├── docs/
│   ├── ARCHITECTURE.md
│   ├── PLUGIN_DEVELOPMENT.md
│   ├── API_REFERENCE.md
│   └── DATABASE_SCHEMA.md
├── migrations/
│   └── 001_initial_schema.sql
├── pkg/
│   ├── engine/
│   │   ├── types.go          # Workflow, WorkflowNode, WorkflowEdge, Event
│   │   ├── dag.go            # DAG構築とトポロジカルソート
│   │   ├── executor.go       # DAG実行エンジン
│   │   └── executor_test.go
│   ├── plugin/
│   │   ├── types.go          # Plugin, HandlerFunc
│   │   ├── registry.go       # グローバルレジストリ
│   │   └── registry_test.go
│   ├── api/
│   │   ├── handlers.go       # Ginハンドラ
│   │   ├── middleware.go     # エラーハンドリングミドルウェア
│   │   └── handlers_test.go
│   └── store/
│       ├── types.go          # Store インターフェース
│       ├── mysql.go          # MySQL/GORM実装
│       ├── models.go         # GORMモデル定義
│       ├── execution.go      # 実行履歴ストア
│       └── mysql_test.go
├── plugins/
│   ├── transform/
│   │   ├── jsonmap.go
│   │   └── jsonmap_test.go
│   ├── sender/
│   │   ├── slack.go
│   │   ├── slack_test.go
│   │   ├── webhook.go
│   │   └── webhook_test.go
│   └── control/
│       ├── conditional.go
│       └── conditional_test.go
├── examples/
│   └── workflows/
│       ├── notify_slack.json
│       └── multi_step.json
└── tests/
    └── integration_test.go
```

### 3.2 ファイル責任の明確化

| ファイルパス | 責任範囲 | 公開API |
|------------|---------|------------|
| `pkg/engine/types.go` | データ構造定義 | `Workflow`, `Event`, `WorkflowNode`, `WorkflowEdge` |
| `pkg/engine/dag.go` | DAG構築・検証 | `BuildDAG()`, `TopologicalSort()` |
| `pkg/engine/executor.go` | 実行制御 | `NewExecutor()`, `Execute()` |
| `pkg/plugin/types.go` | プラグイン型定義 | `Plugin`, `HandlerFunc` |
| `pkg/plugin/registry.go` | プラグイン管理 | `Register()`, `Get()`, `List()` |
| `pkg/api/handlers.go` | HTTPエンドポイント | Ginハンドラ関数群 |
| `pkg/store/mysql.go` | MySQL永続化 | `MySQLStore` |
| `pkg/store/models.go` | GORMモデル | `WorkflowModel`, `ExecutionModel`, `NodeResultModel` |
| `migrations/001_initial_schema.sql` | DBスキーマ | CREATE TABLE文 |

***

## 4. コア実装：完全なコード

### 4.1 pkg/engine/types.go

```go
// Package engine provides the core workflow execution engine.
package engine

import (
	"time"
)

// Event represents an incoming event from external applications.
// It follows a standardized format for consistent processing across workflows.
type Event struct {
	// Topic identifies the event type (e.g., "user.created", "order.completed")
	Topic string `json:"topic"`
	
	// Tenant identifies the source tenant/organization
	Tenant string `json:"tenant"`
	
	// Payload contains the main event data
	Payload map[string]interface{} `json:"payload"`
	
	// Context contains metadata (timestamps, user info, etc.)
	Context map[string]interface{} `json:"context"`
}

// Workflow defines a directed acyclic graph (DAG) of processing nodes.
type Workflow struct {
	// ID is the unique identifier for this workflow
	ID string `json:"id"`
	
	// Name is a human-readable name
	Name string `json:"name"`
	
	// Description explains the workflow's purpose
	Description string `json:"description"`
	
	// Nodes are the processing steps in the workflow
	Nodes []WorkflowNode `json:"nodes"`
	
	// Edges define the execution order and data flow
	Edges []WorkflowEdge `json:"edges"`
	
	// CreatedAt is the workflow creation timestamp
	CreatedAt time.Time `json:"created_at"`
	
	// UpdatedAt is the last modification timestamp
	UpdatedAt time.Time `json:"updated_at"`
}

// WorkflowNode represents a single processing step in the workflow.
type WorkflowNode struct {
	// ID is the unique identifier within this workflow
	ID string `json:"id"`
	
	// PluginID references the plugin to execute (e.g., "transform.jsonmap")
	PluginID string `json:"plugin_id"`
	
	// Config contains plugin-specific configuration
	Config map[string]interface{} `json:"config"`
}

// WorkflowEdge defines a dependency between two nodes.
type WorkflowEdge struct {
	// From is the source node ID
	From string `json:"from"`
	
	// To is the target node ID
	To string `json:"to"`
}

// ExecutionResult stores the result of a workflow execution.
type ExecutionResult struct {
	// ExecutionID is the unique identifier for this execution
	ExecutionID string `json:"execution_id"`
	
	// WorkflowID is the workflow that was executed
	WorkflowID string `json:"workflow_id"`
	
	// Status is "running", "completed", or "failed"
	Status string `json:"status"`
	
	// StartedAt is when execution began
	StartedAt time.Time `json:"started_at"`
	
	// CompletedAt is when execution finished (nil if still running)
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	
	// Error contains error details if Status is "failed"
	Error string `json:"error,omitempty"`
	
	// NodeResults stores the output of each node
	NodeResults map[string]NodeResult `json:"node_results"`
}

// NodeResult stores the result of a single node execution.
type NodeResult struct {
	// NodeID is the node that was executed
	NodeID string `json:"node_id"`
	
	// PluginID is the plugin that was used
	PluginID string `json:"plugin_id"`
	
	// Input is the data passed to the handler
	Input map[string]interface{} `json:"input"`
	
	// Output is the data returned from the handler
	Output map[string]interface{} `json:"output"`
	
	// Error contains error details if the node failed
	Error string `json:"error,omitempty"`
	
	// Duration is how long the node took to execute
	Duration time.Duration `json:"duration"`
}
```

### 4.2 pkg/plugin/types.go

```go
// Package plugin provides the plugin system for extending workflow functionality.
package plugin

import (
	"context"
	
	z "github.com/Oudwins/zog"
)

// HandlerFunc is the function signature for plugin handlers.
// It receives a context (for cancellation/timeout) and input data,
// and returns output data or an error.
type HandlerFunc func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error)

// Plugin defines a reusable processing component.
// Each plugin must provide input/output schemas and a handler function.
type Plugin struct {
	// ID is the unique identifier (e.g., "transform.jsonmap")
	ID string
	
	// Description explains what the plugin does
	Description string
	
	// InputSchema validates the handler's input data
	InputSchema *z.Schema
	
	// OutputSchema validates the handler's output data
	OutputSchema *z.Schema
	
	// Handler is the function that performs the actual work
	Handler HandlerFunc
}
```

### 4.3 pkg/plugin/registry.go

```go
package plugin

import (
	"fmt"
	"sync"
)

// globalRegistry stores all registered plugins.
var (
	globalRegistry = make(map[string]*Plugin)
	registryMutex  sync.RWMutex
)

// Register adds a plugin to the global registry.
// This is typically called from plugin packages' init() functions.
// Panics if a plugin with the same ID is already registered.
func Register(p *Plugin) {
	registryMutex.Lock()
	defer registryMutex.Unlock()
	
	if p.ID == "" {
		panic("plugin ID cannot be empty")
	}
	
	if _, exists := globalRegistry[p.ID]; exists {
		panic(fmt.Sprintf("duplicate plugin registration: %s", p.ID))
	}
	
	globalRegistry[p.ID] = p
}

// Get retrieves a plugin by ID.
// Returns the plugin and true if found, nil and false otherwise.
func Get(id string) (*Plugin, bool) {
	registryMutex.RLock()
	defer registryMutex.RUnlock()
	
	p, ok := globalRegistry[id]
	return p, ok
}

// List returns all registered plugins.
// The returned slice is a copy and safe to modify.
func List() []*Plugin {
	registryMutex.RLock()
	defer registryMutex.RUnlock()
	
	plugins := make([]*Plugin, 0, len(globalRegistry))
	for _, p := range globalRegistry {
		plugins = append(plugins, p)
	}
	return plugins
}

// GlobalRegistry returns a copy of the registry map.
// This is primarily for passing to the executor.
func GlobalRegistry() map[string]*Plugin {
	registryMutex.RLock()
	defer registryMutex.RUnlock()
	
	copy := make(map[string]*Plugin, len(globalRegistry))
	for k, v := range globalRegistry {
		copy[k] = v
	}
	return copy
}
```

### 4.4 pkg/engine/dag.go

```go
package engine

import (
	"fmt"
	
	"github.com/gammazero/toposort"
	"github.com/heimdalr/dag"
)

// WorkflowDAG represents a workflow as a directed acyclic graph.
type WorkflowDAG struct {
	dag      *dag.DAG
	nodeMap  map[string]dag.IDInterface // nodeID -> dag vertex ID
	workflow *Workflow
}

// BuildDAG constructs a DAG from a workflow definition.
// It validates that:
// 1. All edge references point to existing nodes
// 2. The graph is acyclic (enforced by heimdalr/dag)
// 3. All nodes have valid plugin references (checked later by executor)
func BuildDAG(wf *Workflow) (*WorkflowDAG, error) {
	d := dag.NewDAG()
	nodeMap := make(map[string]dag.IDInterface)
	
	// Create a map for quick node lookup
	nodeExists := make(map[string]bool)
	for i := range wf.Nodes {
		nodeExists[wf.Nodes[i].ID] = true
	}
	
	// Add all nodes as vertices
	for i := range wf.Nodes {
		node := &wf.Nodes[i]
		
		// Add vertex to DAG
		vertexID, err := d.AddVertex(node)
		if err != nil {
			return nil, fmt.Errorf("failed to add vertex %s: %w", node.ID, err)
		}
		
		nodeMap[node.ID] = vertexID
	}
	
	// Add all edges
	for _, edge := range wf.Edges {
		// Validate edge references
		if !nodeExists[edge.From] {
			return nil, fmt.Errorf("edge references non-existent source node: %s", edge.From)
		}
		if !nodeExists[edge.To] {
			return nil, fmt.Errorf("edge references non-existent target node: %s", edge.To)
		}
		
		fromVertex := nodeMap[edge.From]
		toVertex := nodeMap[edge.To]
		
		// AddEdge automatically detects cycles and returns an error
		if err := d.AddEdge(fromVertex, toVertex); err != nil {
			return nil, fmt.Errorf("failed to add edge %s->%s (possible cycle): %w", 
				edge.From, edge.To, err)
		}
	}
	
	return &WorkflowDAG{
		dag:      d,
		nodeMap:  nodeMap,
		workflow: wf,
	}, nil
}

// TopologicalSort returns nodes in execution order.
// Nodes with no dependencies come first, and all dependencies are
// guaranteed to appear before their dependents.
func (wd *WorkflowDAG) TopologicalSort() ([]string, error) {
	// Build reverse map: vertex ID -> node ID
	vertexToNode := make(map[dag.IDInterface]string)
	for nodeID, vertexID := range wd.nodeMap {
		vertexToNode[vertexID] = nodeID
	}
	
	// Extract all edges from the DAG
	var edges []toposort.Edge
	for vertexID := range wd.nodeMap {
		children, err := wd.dag.GetChildren(vertexID)
		if err != nil {
			continue
		}
		
		for childID := range children {
			fromNode := vertexToNode[vertexID]
			toNode := vertexToNode[childID]
			edges = append(edges, toposort.Edge{From: fromNode, To: toNode})
		}
	}
	
	// Perform topological sort
	sortedNodes, err := toposort.Toposort(edges)
	if err != nil {
		return nil, fmt.Errorf("topological sort failed: %w", err)
	}
	
	return sortedNodes, nil
}

// GetDependencies returns all nodes that must execute before the given node.
func (wd *WorkflowDAG) GetDependencies(nodeID string) ([]string, error) {
	vertexID, ok := wd.nodeMap[nodeID]
	if !ok {
		return nil, fmt.Errorf("node not found: %s", nodeID)
	}
	
	// Get all ancestors (nodes that must execute before this one)
	ancestors, err := wd.dag.GetAncestors(vertexID)
	if err != nil {
		return nil, fmt.Errorf("failed to get ancestors: %w", err)
	}
	
	// Convert vertex IDs back to node IDs
	vertexToNode := make(map[dag.IDInterface]string)
	for nID, vID := range wd.nodeMap {
		vertexToNode[vID] = nID
	}
	
	deps := make([]string, 0, len(ancestors))
	for ancestorID := range ancestors {
		deps = append(deps, vertexToNode[ancestorID])
	}
	
	return deps, nil
}
```

### 4.5 pkg/engine/executor.go

```go
package engine

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/yourproject/pkg/plugin"
)

// Executor orchestrates workflow execution.
type Executor struct {
	pluginRegistry map[string]*plugin.Plugin
	maxWorkers     int
	logger         *slog.Logger
}

// NewExecutor creates a new workflow executor.
func NewExecutor(registry map[string]*plugin.Plugin, maxWorkers int, logger *slog.Logger) *Executor {
	if logger == nil {
		logger = slog.Default()
	}

	return &Executor{
		pluginRegistry: registry,
		maxWorkers:     maxWorkers,
		logger:         logger,
	}
}

// Execute runs a workflow with the given initial data.
func (e *Executor) Execute(ctx context.Context, wf *Workflow, initialData map[string]interface{}) (*ExecutionResult, error) {
	executionID := fmt.Sprintf("exec_%d", time.Now().UnixNano())
	startTime := time.Now()

	result := &ExecutionResult{
		ExecutionID: executionID,
		WorkflowID:  wf.ID,
		Status:      "running",
		StartedAt:   startTime,
		NodeResults: make(map[string]NodeResult),
	}

	e.logger.Info("starting workflow execution",
		"execution_id", executionID,
		"workflow_id", wf.ID,
		"workflow_name", wf.Name)

	// Build DAG
	workflowDAG, err := BuildDAG(wf)
	if err != nil {
		return e.failExecution(result, fmt.Sprintf("DAG construction failed: %v", err))
	}

	// Get execution order (used here to ensure all nodes are iterated, though execution order is dynamic)
	order, err := workflowDAG.TopologicalSort()
	if err != nil {
		return e.failExecution(result, fmt.Sprintf("topological sort failed: %v", err))
	}

	e.logger.Debug("execution plan validated", "execution_id", executionID, "node_count", len(order))

	// Shared state for concurrent execution
	var (
		mu          sync.Mutex                            // Protects nodeOutputs and result.NodeResults
		nodeOutputs = make(map[string]map[string]interface{}) // Store outputs
		nodeDone    = make(map[string]chan struct{})      // Signals when a node is done
		sem         = make(chan struct{}, e.maxWorkers)   // Semaphore for limiting concurrency
		wg          sync.WaitGroup                        // Wait for all nodes to finish
		execErr     error                                 // Capture first execution error
		once        sync.Once                             // Ensure error is set only once
	)

	// Initialize state
	nodeOutputs["__input__"] = initialData
	for _, nodeID := range order {
		nodeDone[nodeID] = make(chan struct{})
	}

	// Launch a goroutine for every node
	for _, nodeID := range order {
		wg.Add(1)
		go func(nID string) {
			defer wg.Done()
			defer close(nodeDone[nID]) // Always signal completion to avoid deadlocks

			// 1. Wait for dependencies
			deps, _ := workflowDAG.GetDependencies(nID) // Error ignored as DAG is already validated
			for _, depID := range deps {
				select {
				case <-ctx.Done():
					return // Context cancelled
				case <-nodeDone[depID]:
					// Dependency finished, continue
				}
			}

			// Check if we should abort (due to context or previous error)
			if ctx.Err() != nil {
				return
			}
			// Simple check: if global error exists, skip execution (fail fast)
			mu.Lock()
			if execErr != nil {
				mu.Unlock()
				return
			}
			mu.Unlock()

			// 2. Acquire worker slot (limit concurrency)
			select {
			case <-ctx.Done():
				return
			case sem <- struct{}{}:
				defer func() { <-sem }()
			}

			nodeStartTime := time.Now()

			// Get node definition
			node := e.getNodeByID(wf, nID)
			
			// Get plugin
			p, ok := e.pluginRegistry[node.PluginID]
			if !ok {
				e.setError(&once, &execErr, fmt.Errorf("plugin not found: %s", node.PluginID))
				return
			}

			// Collect input (Requires Lock)
			mu.Lock()
			input := e.collectInput(wf, nID, nodeOutputs, node.Config)
			mu.Unlock()

			// Validate input
			var validatedInput interface{}
			if p.InputSchema != nil {
				if errs := p.InputSchema.Parse(input, &validatedInput); errs != nil {
					err := fmt.Errorf("input validation failed for node %s: %v", nID, errs)
					e.recordResult(&mu, result, nID, node.PluginID, input, nil, err, time.Since(nodeStartTime))
					e.setError(&once, &execErr, err)
					return
				}
			}

			// Execute handler with panic recovery
			var output map[string]interface{}
			var handlerErr error
			func() {
				defer func() {
					if r := recover(); r != nil {
						handlerErr = fmt.Errorf("handler panicked: %v", r)
					}
				}()
				output, handlerErr = p.Handler(ctx, input)
			}()

			if handlerErr != nil {
				err := fmt.Errorf("handler failed for node %s: %w", nID, handlerErr)
				e.recordResult(&mu, result, nID, node.PluginID, input, nil, err, time.Since(nodeStartTime))
				e.setError(&once, &execErr, err)
				return
			}

			// Validate output
			var validatedOutput interface{}
			if p.OutputSchema != nil {
				if errs := p.OutputSchema.Parse(output, &validatedOutput); errs != nil {
					err := fmt.Errorf("output validation failed for node %s: %v", nID, errs)
					e.recordResult(&mu, result, nID, node.PluginID, input, output, err, time.Since(nodeStartTime))
					e.setError(&once, &execErr, err)
					return
				}
			}

			// Store success result (Requires Lock)
			mu.Lock()
			nodeOutputs[nID] = output
			result.NodeResults[nID] = NodeResult{
				NodeID:   nID,
				PluginID: node.PluginID,
				Input:    input,
				Output:   output,
				Duration: time.Since(nodeStartTime),
			}
			mu.Unlock()

			e.logger.Debug("node execution completed", "node_id", nID, "duration_ms", time.Since(nodeStartTime).Milliseconds())
		}(nodeID)
	}

	// Wait for all nodes
	wg.Wait()

	// Check final status
	if ctx.Err() != nil {
		result.Status = "failed"
		result.Error = "execution cancelled"
	} else if execErr != nil {
		result.Status = "failed"
		result.Error = execErr.Error()
	} else {
		result.Status = "completed"
	}

	completedAt := time.Now()
	result.CompletedAt = &completedAt
	
	e.logger.Info("workflow execution finished", 
		"execution_id", executionID, 
		"status", result.Status,
		"duration_ms", time.Since(startTime).Milliseconds())

	return result, nil
}

// Helper methods

func (e *Executor) getNodeByID(wf *Workflow, nodeID string) *WorkflowNode {
	for i := range wf.Nodes {
		if wf.Nodes[i].ID == nodeID {
			return &wf.Nodes[i]
		}
	}
	return nil
}

func (e *Executor) collectInput(wf *Workflow, nodeID string, outputs map[string]map[string]interface{}, config map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{})
	for _, edge := range wf.Edges {
		if edge.To == nodeID {
			for k, v := range outputs[edge.From] {
				merged[k] = v
			}
		}
	}
	// If no incoming edges, use initial input
	hasIncoming := false
	for _, edge := range wf.Edges {
		if edge.To == nodeID {
			hasIncoming = true
			break
		}
	}
	if !hasIncoming {
		for k, v := range outputs["__input__"] {
			merged[k] = v
		}
	}
	// Config overrides
	for k, v := range config {
		merged[k] = v
	}
	return merged
}

func (e *Executor) failExecution(result *ExecutionResult, msg string) (*ExecutionResult, error) {
	result.Status = "failed"
	result.Error = msg
	completedAt := time.Now()
	result.CompletedAt = &completedAt
	return result, fmt.Errorf(msg)
}

func (e *Executor) setError(once *sync.Once, target *error, err error) {
	once.Do(func() {
		*target = err
	})
}

func (e *Executor) recordResult(mu *sync.Mutex, result *ExecutionResult, nodeID, pluginID string, input, output map[string]interface{}, err error, duration time.Duration) {
	mu.Lock()
	defer mu.Unlock()
	
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}

	result.NodeResults[nodeID] = NodeResult{
		NodeID:   nodeID,
		PluginID: pluginID,
		Input:    input,
		Output:   output,
		Error:    errMsg,
		Duration: duration,
	}
}
```

### 4.6 pkg/store/types.go

```go
// Package store provides data persistence interfaces and implementations.
package store

import (
	"github.com/yourproject/pkg/engine"
)

// WorkflowStore manages workflow definitions.
type WorkflowStore interface {
	// Save stores or updates a workflow
	Save(wf *engine.Workflow) error
	
	// Get retrieves a workflow by ID
	Get(id string) (*engine.Workflow, error)
	
	// Delete removes a workflow
	Delete(id string) error
	
	// List returns all workflows
	List() ([]*engine.Workflow, error)
}

// ExecutionStore manages execution history.
type ExecutionStore interface {
	// Save stores an execution result
	Save(result *engine.ExecutionResult) error
	
	// Get retrieves an execution result by ID
	Get(id string) (*engine.ExecutionResult, error)
	
	// ListByWorkflow returns all executions for a workflow
	ListByWorkflow(workflowID string) ([]*engine.ExecutionResult, error)
}
```

### 4.7 pkg/store/models.go および mysql.go

#### 4.7.1 migrations/001_initial_schema.sql

```sql
-- ワークフローテーブル
CREATE TABLE IF NOT EXISTS workflows (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    nodes_json JSON NOT NULL,
    edges_json JSON NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_created_at (created_at),
    INDEX idx_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 実行履歴テーブル
CREATE TABLE IF NOT EXISTS executions (
    execution_id VARCHAR(255) PRIMARY KEY,
    workflow_id VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL,
    started_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP NULL,
    error TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_workflow_id (workflow_id),
    INDEX idx_status (status),
    INDEX idx_started_at (started_at),
    FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ノード実行結果テーブル
CREATE TABLE IF NOT EXISTS node_results (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    execution_id VARCHAR(255) NOT NULL,
    node_id VARCHAR(255) NOT NULL,
    plugin_id VARCHAR(255) NOT NULL,
    input_json JSON NOT NULL,
    output_json JSON,
    error TEXT,
    duration_ms BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_execution_id (execution_id),
    INDEX idx_node_id (node_id),
    FOREIGN KEY (execution_id) REFERENCES executions(execution_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

#### 4.7.2 pkg/store/models.go

```go
package store

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
	
	"github.com/yourproject/pkg/engine"
)

// JSONMap is a custom type for storing map[string]interface{} as JSON in MySQL
type JSONMap map[string]interface{}

// Scan implements sql.Scanner interface
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONMap)
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSON value: %v", value)
	}
	
	var result map[string]interface{}
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}
	
	*j = result
	return nil
}

// Value implements driver.Valuer interface
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return json.Marshal(make(map[string]interface{}))
	}
	return json.Marshal(j)
}

// JSONNodeArray is a custom type for storing []engine.WorkflowNode as JSON
type JSONNodeArray []engine.WorkflowNode

// Scan implements sql.Scanner interface
func (j *JSONNodeArray) Scan(value interface{}) error {
	if value == nil {
		*j = []engine.WorkflowNode{}
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSON value: %v", value)
	}
	
	var result []engine.WorkflowNode
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}
	
	*j = result
	return nil
}

// Value implements driver.Valuer interface
func (j JSONNodeArray) Value() (driver.Value, error) {
	if j == nil {
		return json.Marshal([]engine.WorkflowNode{})
	}
	return json.Marshal(j)
}

// JSONEdgeArray is a custom type for storing []engine.WorkflowEdge as JSON
type JSONEdgeArray []engine.WorkflowEdge

// Scan implements sql.Scanner interface
func (j *JSONEdgeArray) Scan(value interface{}) error {
	if value == nil {
		*j = []engine.WorkflowEdge{}
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSON value: %v", value)
	}
	
	var result []engine.WorkflowEdge
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}
	
	*j = result
	return nil
}

// Value implements driver.Valuer interface
func (j JSONEdgeArray) Value() (driver.Value, error) {
	if j == nil {
		return json.Marshal([]engine.WorkflowEdge{})
	}
	return json.Marshal(j)
}

// WorkflowModel is the GORM model for workflows table
type WorkflowModel struct {
	ID          string        `gorm:"column:id;primaryKey"`
	Name        string        `gorm:"column:name;not null"`
	Description string        `gorm:"column:description"`
	NodesJSON   JSONNodeArray `gorm:"column:nodes_json;type:json;not null"`
	EdgesJSON   JSONEdgeArray `gorm:"column:edges_json;type:json;not null"`
	CreatedAt   time.Time     `gorm:"column:created_at;not null"`
	UpdatedAt   time.Time     `gorm:"column:updated_at;not null"`
}

// TableName specifies the table name for GORM
func (WorkflowModel) TableName() string {
	return "workflows"
}

// ToWorkflow converts WorkflowModel to engine.Workflow
func (wm *WorkflowModel) ToWorkflow() *engine.Workflow {
	return &engine.Workflow{
		ID:          wm.ID,
		Name:        wm.Name,
		Description: wm.Description,
		Nodes:       []engine.WorkflowNode(wm.NodesJSON),
		Edges:       []engine.WorkflowEdge(wm.EdgesJSON),
		CreatedAt:   wm.CreatedAt,
		UpdatedAt:   wm.UpdatedAt,
	}
}

// FromWorkflow converts engine.Workflow to WorkflowModel
func (wm *WorkflowModel) FromWorkflow(wf *engine.Workflow) {
	wm.ID = wf.ID
	wm.Name = wf.Name
	wm.Description = wf.Description
	wm.NodesJSON = JSONNodeArray(wf.Nodes)
	wm.EdgesJSON = JSONEdgeArray(wf.Edges)
	wm.CreatedAt = wf.CreatedAt
	wm.UpdatedAt = wf.UpdatedAt
}

// ExecutionModel is the GORM model for executions table
type ExecutionModel struct {
	ExecutionID string     `gorm:"column:execution_id;primaryKey"`
	WorkflowID  string     `gorm:"column:workflow_id;not null;index"`
	Status      string     `gorm:"column:status;not null;index"`
	StartedAt   time.Time  `gorm:"column:started_at;not null;index"`
	CompletedAt *time.Time `gorm:"column:completed_at"`
	Error       string     `gorm:"column:error;type:text"`
	CreatedAt   time.Time  `gorm:"column:created_at;not null"`
	
	// Relationship
	NodeResults []NodeResultModel `gorm:"foreignKey:ExecutionID;references:ExecutionID"`
}

// TableName specifies the table name for GORM
func (ExecutionModel) TableName() string {
	return "executions"
}

// ToExecutionResult converts ExecutionModel to engine.ExecutionResult
func (em *ExecutionModel) ToExecutionResult() *engine.ExecutionResult {
	nodeResults := make(map[string]engine.NodeResult)
	for _, nr := range em.NodeResults {
		nodeResults[nr.NodeID] = engine.NodeResult{
			NodeID:   nr.NodeID,
			PluginID: nr.PluginID,
			Input:    map[string]interface{}(nr.InputJSON),
			Output:   map[string]interface{}(nr.OutputJSON),
			Error:    nr.Error,
			Duration: time.Duration(nr.DurationMs) * time.Millisecond,
		}
	}
	
	return &engine.ExecutionResult{
		ExecutionID: em.ExecutionID,
		WorkflowID:  em.WorkflowID,
		Status:      em.Status,
		StartedAt:   em.StartedAt,
		CompletedAt: em.CompletedAt,
		Error:       em.Error,
		NodeResults: nodeResults,
	}
}

// FromExecutionResult converts engine.ExecutionResult to ExecutionModel
func (em *ExecutionModel) FromExecutionResult(result *engine.ExecutionResult) {
	em.ExecutionID = result.ExecutionID
	em.WorkflowID = result.WorkflowID
	em.Status = result.Status
	em.StartedAt = result.StartedAt
	em.CompletedAt = result.CompletedAt
	em.Error = result.Error
	em.CreatedAt = time.Now()
	
	em.NodeResults = make([]NodeResultModel, 0, len(result.NodeResults))
	for _, nr := range result.NodeResults {
		nrModel := NodeResultModel{
			ExecutionID: result.ExecutionID,
			NodeID:      nr.NodeID,
			PluginID:    nr.PluginID,
			InputJSON:   JSONMap(nr.Input),
			OutputJSON:  JSONMap(nr.Output),
			Error:       nr.Error,
			DurationMs:  int64(nr.Duration.Milliseconds()),
		}
		em.NodeResults = append(em.NodeResults, nrModel)
	}
}

// NodeResultModel is the GORM model for node_results table
type NodeResultModel struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ExecutionID string    `gorm:"column:execution_id;not null;index"`
	NodeID      string    `gorm:"column:node_id;not null;index"`
	PluginID    string    `gorm:"column:plugin_id;not null"`
	InputJSON   JSONMap   `gorm:"column:input_json;type:json;not null"`
	OutputJSON  JSONMap   `gorm:"column:output_json;type:json"`
	Error       string    `gorm:"column:error;type:text"`
	DurationMs  int64     `gorm:"column:duration_ms;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;not null"`
}

// TableName specifies the table name for GORM
func (NodeResultModel) TableName() string {
	return "node_results"
}
```

#### 4.7.3 pkg/store/mysql.go

```go
package store

import (
	"fmt"
	"log/slog"
	
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	
	"github.com/yourproject/pkg/engine"
)

// MySQLStore is a MySQL/GORM implementation of WorkflowStore and ExecutionStore.
// It provides persistent storage for workflows and execution results.
type MySQLStore struct {
	db     *gorm.DB
	logger *slog.Logger
}

// MySQLConfig holds MySQL connection configuration
type MySQLConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	
	// Connection pool settings
	MaxOpenConns int
	MaxIdleConns int
	
	// GORM settings
	LogLevel logger.LogLevel
}

// NewMySQLStore creates a new MySQL store with the given configuration.
func NewMySQLStore(config MySQLConfig, log *slog.Logger) (*MySQLStore, error) {
	if log == nil {
		log = slog.Default()
	}
	
	// Build DSN (Data Source Name)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
	)
	
	// Configure GORM logger
	gormLogger := logger.Default
	if config.LogLevel != 0 {
		gormLogger = logger.Default.LogMode(config.LogLevel)
	}
	
	// Open database connection
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	
	// Get underlying *sql.DB to configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying *sql.DB: %w", err)
	}
	
	// Set connection pool settings
	if config.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	} else {
		sqlDB.SetMaxOpenConns(100) // Default
	}
	
	if config.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	} else {
		sqlDB.SetMaxIdleConns(10) // Default
	}
	
	// Test connection
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping MySQL: %w", err)
	}
	
	log.Info("MySQL connection established",
		"host", config.Host,
		"port", config.Port,
		"database", config.Database)
	
	return &MySQLStore{
		db:     db,
		logger: log,
	}, nil
}

// Close closes the database connection
func (s *MySQLStore) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Save stores or updates a workflow
func (s *MySQLStore) Save(wf *engine.Workflow) error {
	if wf.ID == "" {
		return fmt.Errorf("workflow ID cannot be empty")
	}
	
	var model WorkflowModel
	model.FromWorkflow(wf)
	
	// Use GORM's Save method (INSERT or UPDATE)
	if err := s.db.Save(&model).Error; err != nil {
		s.logger.Error("failed to save workflow", "workflow_id", wf.ID, "error", err)
		return fmt.Errorf("failed to save workflow: %w", err)
	}
	
	s.logger.Debug("workflow saved", "workflow_id", wf.ID)
	return nil
}

// Get retrieves a workflow by ID
func (s *MySQLStore) Get(id string) (*engine.Workflow, error) {
	var model WorkflowModel
	
	if err := s.db.Where("id = ?", id).First(&model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("workflow not found: %s", id)
		}
		s.logger.Error("failed to get workflow", "workflow_id", id, "error", err)
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}
	
	return model.ToWorkflow(), nil
}

// Delete removes a workflow
func (s *MySQLStore) Delete(id string) error {
	result := s.db.Where("id = ?", id).Delete(&WorkflowModel{})
	
	if result.Error != nil {
		s.logger.Error("failed to delete workflow", "workflow_id", id, "error", result.Error)
		return fmt.Errorf("failed to delete workflow: %w", result.Error)
	}
	
	if result.RowsAffected == 0 {
		return fmt.Errorf("workflow not found: %s", id)
	}
	
	s.logger.Debug("workflow deleted", "workflow_id", id)
	return nil
}

// List returns all workflows
func (s *MySQLStore) List() ([]*engine.Workflow, error) {
	var models []WorkflowModel
	
	if err := s.db.Order("created_at DESC").Find(&models).Error; err != nil {
		s.logger.Error("failed to list workflows", "error", err)
		return nil, fmt.Errorf("failed to list workflows: %w", err)
	}
	
	workflows := make([]*engine.Workflow, len(models))
	for i, model := range models {
		workflows[i] = model.ToWorkflow()
	}
	
	return workflows, nil
}

// SaveExecution stores an execution result with all node results in a transaction
func (s *MySQLStore) SaveExecution(result *engine.ExecutionResult) error {
	if result.ExecutionID == "" {
		return fmt.Errorf("execution ID cannot be empty")
	}
	
	var model ExecutionModel
	model.FromExecutionResult(result)
	
	// Use transaction to ensure atomicity
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Save execution
		if err := tx.Save(&model).Error; err != nil {
			return fmt.Errorf("failed to save execution: %w", err)
		}
		
		// Delete existing node results (in case of update)
		if err := tx.Where("execution_id = ?", result.ExecutionID).Delete(&NodeResultModel{}).Error; err != nil {
			return fmt.Errorf("failed to delete old node results: %w", err)
		}
		
		// Save new node results
		if len(model.NodeResults) > 0 {
			if err := tx.Create(&model.NodeResults).Error; err != nil {
				return fmt.Errorf("failed to save node results: %w", err)
			}
		}
		
		return nil
	})
	
	if err != nil {
		s.logger.Error("failed to save execution", "execution_id", result.ExecutionID, "error", err)
		return err
	}
	
	s.logger.Debug("execution saved", "execution_id", result.ExecutionID, "node_count", len(model.NodeResults))
	return nil
}

// GetExecution retrieves an execution result by ID with all node results
func (s *MySQLStore) GetExecution(id string) (*engine.ExecutionResult, error) {
	var model ExecutionModel
	
	// Preload node results
	if err := s.db.Preload("NodeResults").Where("execution_id = ?", id).First(&model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("execution not found: %s", id)
		}
		s.logger.Error("failed to get execution", "execution_id", id, "error", err)
		return nil, fmt.Errorf("failed to get execution: %w", err)
	}
	
	return model.ToExecutionResult(), nil
}

// ListExecutionsByWorkflow returns all executions for a workflow
func (s *MySQLStore) ListExecutionsByWorkflow(workflowID string) ([]*engine.ExecutionResult, error) {
	var models []ExecutionModel
	
	// Preload node results for all executions
	if err := s.db.Preload("NodeResults").
		Where("workflow_id = ?", workflowID).
		Order("started_at DESC").
		Find(&models).Error; err != nil {
		s.logger.Error("failed to list executions", "workflow_id", workflowID, "error", err)
		return nil, fmt.Errorf("failed to list executions: %w", err)
	}
	
	results := make([]*engine.ExecutionResult, len(models))
	for i, model := range models {
		results[i] = model.ToExecutionResult()
	}
	
	return results, nil
}
```

### 4.8 pkg/api/handlers.go

```go
// Package api provides HTTP handlers for the REST API.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"
	
	"github.com/gin-gonic/gin"
	"github.com/yourproject/pkg/engine"
	"github.com/yourproject/pkg/plugin"
	"github.com/yourproject/pkg/store"
)

// Handlers contains all HTTP request handlers.
type Handlers struct {
	store    *store.MySQLStore
	executor *engine.Executor
	logger   *slog.Logger
}

// NewHandlers creates a new Handlers instance.
func NewHandlers(s *store.MySQLStore, exec *engine.Executor, logger *slog.Logger) *Handlers {
	if logger == nil {
		logger = slog.Default()
	}
	
	return &Handlers{
		store:    s,
		executor: exec,
		logger:   logger,
	}
}

// RegisterWorkflow handles POST /api/workflows
func (h *Handlers) RegisterWorkflow(c *gin.Context) {
	var wf engine.Workflow
	if err := c.ShouldBindJSON(&wf); err != nil {
		h.logger.Error("failed to parse workflow JSON", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}
	
	// Set timestamps
	now := time.Now()
	if wf.CreatedAt.IsZero() {
		wf.CreatedAt = now
	}
	wf.UpdatedAt = now
	
	// Validate workflow structure
	if wf.ID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "workflow ID is required",
		})
		return
	}
	
	if len(wf.Nodes) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "workflow must have at least one node",
		})
		return
	}
	
	// Save to store
	if err := h.store.Save(&wf); err != nil {
		h.logger.Error("failed to save workflow", "workflow_id", wf.ID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to save workflow",
			"details": err.Error(),
		})
		return
	}
	
	h.logger.Info("workflow registered", "workflow_id", wf.ID, "workflow_name", wf.Name)
	
	c.JSON(http.StatusCreated, gin.H{
		"id":      wf.ID,
		"name":    wf.Name,
		"message": "workflow registered successfully",
	})
}

// GetWorkflow handles GET /api/workflows/:id
func (h *Handlers) GetWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	
	wf, err := h.store.Get(workflowID)
	if err != nil {
		h.logger.Warn("workflow not found", "workflow_id", workflowID)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "workflow not found",
			"id":    workflowID,
		})
		return
	}
	
	c.JSON(http.StatusOK, wf)
}

// ListWorkflows handles GET /api/workflows
func (h *Handlers) ListWorkflows(c *gin.Context) {
	workflows, err := h.store.List()
	if err != nil {
		h.logger.Error("failed to list workflows", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to list workflows",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"workflows": workflows,
		"count":     len(workflows),
	})
}

// ExecuteWorkflow handles POST /api/workflows/:id/execute
func (h *Handlers) ExecuteWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	
	// Get workflow
	wf, err := h.store.Get(workflowID)
	if err != nil {
		h.logger.Warn("workflow not found for execution", "workflow_id", workflowID)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "workflow not found",
			"id":    workflowID,
		})
		return
	}
	
	// Parse event data
	var event engine.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		h.logger.Error("failed to parse event JSON", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid event payload",
			"details": err.Error(),
		})
		return
	}
	
	// Execute workflow with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	result, err := h.executor.Execute(ctx, wf, event.Payload)
	if err != nil {
		h.logger.Error("workflow execution failed",
			"workflow_id", workflowID,
			"execution_id", result.ExecutionID,
			"error", err)
		
		// Save failed execution
		_ = h.store.SaveExecution(result)
		
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":        "workflow execution failed",
			"details":      err.Error(),
			"execution_id": result.ExecutionID,
		})
		return
	}
	
	// Save successful execution
	if err := h.store.SaveExecution(result); err != nil {
		h.logger.Error("failed to save execution result", "execution_id", result.ExecutionID, "error", err)
	}
	
	c.JSON(http.StatusOK, gin.H{
		"status":       result.Status,
		"workflow_id":  workflowID,
		"execution_id": result.ExecutionID,
	})
}

// GetExecution handles GET /api/executions/:id
func (h *Handlers) GetExecution(c *gin.Context) {
	executionID := c.Param("id")
	
	result, err := h.store.GetExecution(executionID)
	if err != nil {
		h.logger.Warn("execution not found", "execution_id", executionID)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "execution not found",
			"id":    executionID,
		})
		return
	}
	
	c.JSON(http.StatusOK, result)
}

// GetPlugins handles GET /api/plugins
func (h *Handlers) GetPlugins(c *gin.Context) {
	plugins := plugin.List()
	
	pluginInfos := make([]gin.H, 0, len(plugins))
	for _, p := range plugins {
		pluginInfos = append(pluginInfos, gin.H{
			"id":                p.ID,
			"description":       p.Description,
			"has_input_schema":  p.InputSchema != nil,
			"has_output_schema": p.OutputSchema != nil,
		})
	}
	
	c.JSON(http.StatusOK, gin.H{
		"plugins": pluginInfos,
		"count":   len(pluginInfos),
	})
}
```

### 4.9 plugins/transform/jsonmap.go

```go
// Package transform provides data transformation plugins.
package transform

import (
	"context"
	"fmt"
	
	"github.com/yourproject/pkg/plugin"
	z "github.com/Oudwins/zog"
)

func init() {
	// Define input schema
	inputSchema := z.Struct(z.Schema{
		"mapping": z.Map(z.String(), z.String()).Required().Desc("A map of old field names to new field names"),
		"data":    z.Map(z.String(), z.Any()).Required().Desc("The data object to transform"),
	})
	
	// Define output schema
	outputSchema := z.Struct(z.Schema{
		"result": z.Map(z.String(), z.Any()).Required().Desc("The transformed data object"),
	})
	
	// Register plugin
	plugin.Register(&plugin.Plugin{
		ID:           "transform.jsonmap",
		Description:  "Renames fields in a JSON object according to a mapping",
		InputSchema:  &inputSchema,
		OutputSchema: &outputSchema,
		Handler:      handleJSONMap,
	})
}

type jsonMapInput struct {
	Mapping map[string]string      `json:"mapping"`
	Data    map[string]interface{} `json:"data"`
}

func handleJSONMap(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	// Parse input
	var parsed jsonMapInput
	
	// Extract fields manually (Zog already validated)
	mapping, ok := input["mapping"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("mapping must be a map")
	}
	
	data, ok := input["data"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("data must be a map")
	}
	
	// Convert mapping to string map
	stringMapping := make(map[string]string)
	for k, v := range mapping {
		vStr, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("mapping values must be strings")
		}
		stringMapping[k] = vStr
	}
	
	// Apply mapping
	result := make(map[string]interface{})
	for oldKey, value := range data {
		newKey, exists := stringMapping[oldKey]
		if exists {
			result[newKey] = value
		} else {
			// Keep unmapped fields as-is
			result[oldKey] = value
		}
	}
	
	return map[string]interface{}{
		"result": result,
	}, nil
}
```

### 4.10 plugins/sender/slack.go

```go
// Package sender provides plugins for sending data to external services.
package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	
	"github.com/yourproject/pkg/plugin"
	z "github.com/Oudwins/zog"
)

func init() {
	inputSchema := z.Struct(z.Schema{
		"webhook_url": z.String().Required().Desc("Slack webhook URL"),
		"text":        z.String().Required().Desc("Message text to send"),
	})
	
	outputSchema := z.Struct(z.Schema{
		"status": z.String().Required().Desc("Result status"),
	})
	
	plugin.Register(&plugin.Plugin{
		ID:           "sender.slack",
		Description:  "Sends a message to Slack via webhook",
		InputSchema:  &inputSchema,
		OutputSchema: &outputSchema,
		Handler:      handleSlack,
	})
}

func handleSlack(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	webhookURL, ok := input["webhook_url"].(string)
	if !ok {
		return nil, fmt.Errorf("webhook_url must be a string")
	}
	
	text, ok := input["text"].(string)
	if !ok {
		return nil, fmt.Errorf("text must be a string")
	}
	
	// Prepare Slack message
	payload := map[string]interface{}{
		"text": text,
	}
	
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}
	
	// Send HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("slack API returned status %d", resp.StatusCode)
	}
	
	return map[string]interface{}{
		"status": "sent",
	}, nil
}
```

### 4.11 plugins/sender/webhook.go

```go
package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	
	"github.com/yourproject/pkg/plugin"
	z "github.com/Oudwins/zog"
)

func init() {
	inputSchema := z.Struct(z.Schema{
		"url":     z.String().Required().Desc("Target URL"),
		"method":  z.String().Required().Desc("HTTP method (GET, POST, PUT, DELETE)"),
		"headers": z.Map(z.String(), z.String()).Optional().Desc("HTTP headers"),
		"body":    z.Any().Optional().Desc("Request body (will be JSON-encoded)"),
	})
	
	outputSchema := z.Struct(z.Schema{
		"status_code": z.Int().Required().Desc("HTTP response status code"),
		"status":      z.String().Required().Desc("Result status"),
	})
	
	plugin.Register(&plugin.Plugin{
		ID:           "sender.webhook",
		Description:  "Sends an HTTP request to any URL",
		InputSchema:  &inputSchema,
		OutputSchema: &outputSchema,
		Handler:      handleWebhook,
	})
}

func handleWebhook(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	url, ok := input["url"].(string)
	if !ok {
		return nil, fmt.Errorf("url must be a string")
	}
	
	method, ok := input["method"].(string)
	if !ok {
		return nil, fmt.Errorf("method must be a string")
	}
	
	// Prepare body
	var bodyBytes []byte
	if body, exists := input["body"]; exists && body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal body: %w", err)
		}
	}
	
	// Create request
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	// Set headers
	if headers, exists := input["headers"]; exists {
		if headerMap, ok := headers.(map[string]interface{}); ok {
			for k, v := range headerMap {
				if vStr, ok := v.(string); ok {
					req.Header.Set(k, vStr)
				}
			}
		}
	}
	
	// Default content type for JSON body
	if len(bodyBytes) > 0 && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	
	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	return map[string]interface{}{
		"status_code": resp.StatusCode,
		"status":      "sent",
	}, nil
}
```

### 4.12 plugins/control/conditional.go

```go
// Package control provides workflow control flow plugins.
package control

import (
	"context"
	"fmt"
	
	"github.com/yourproject/pkg/plugin"
	z "github.com/Oudwins/zog"
)

func init() {
	inputSchema := z.Struct(z.Schema{
		"condition":    z.Bool().Required().Desc("The condition to evaluate"),
		"true_output":  z.Any().Required().Desc("Output if condition is true"),
		"false_output": z.Any().Required().Desc("Output if condition is false"),
	})
	
	outputSchema := z.Struct(z.Schema{
		"result": z.Any().Required().Desc("The selected output based on condition"),
	})
	
	plugin.Register(&plugin.Plugin{
		ID:           "control.conditional",
		Description:  "Returns different outputs based on a boolean condition",
		InputSchema:  &inputSchema,
		OutputSchema: &outputSchema,
		Handler:      handleConditional,
	})
}

func handleConditional(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	condition, ok := input["condition"].(bool)
	if !ok {
		return nil, fmt.Errorf("condition must be a boolean")
	}
	
	trueOutput, hasTrueOutput := input["true_output"]
	falseOutput, hasFalseOutput := input["false_output"]
	
	if !hasTrueOutput || !hasFalseOutput {
		return nil, fmt.Errorf("both true_output and false_output are required")
	}
	
	var result interface{}
	if condition {
		result = trueOutput
	} else {
		result = falseOutput
	}
	
	return map[string]interface{}{
		"result": result,
	}, nil
}
```

### 4.13 main.go

```go
package main

import (
	"log"
	"log/slog"
	"os"
	
	"github.com/gin-gonic/gin"
	"gorm.io/gorm/logger"
	
	"github.com/yourproject/pkg/api"
	"github.com/yourproject/pkg/engine"
	"github.com/yourproject/pkg/plugin"
	"github.com/yourproject/pkg/store"
	
	// Import plugins to trigger init() registration
	_ "github.com/yourproject/plugins/control"
	_ "github.com/yourproject/plugins/sender"
	_ "github.com/yourproject/plugins/transform"
)

func main() {
	// Setup structured logging
	slogger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(slogger)
	
	slogger.Info("starting workflow engine server")
	
	// MySQL configuration from environment variables
	mysqlConfig := store.MySQLConfig{
		Host:         getEnvOrDefault("MYSQL_HOST", "localhost"),
		Port:         getEnvIntOrDefault("MYSQL_PORT", 3306),
		User:         getEnvOrDefault("MYSQL_USER", "root"),
		Password:     getEnvOrDefault("MYSQL_PASSWORD", ""),
		Database:     getEnvOrDefault("MYSQL_DATABASE", "workflow_engine"),
		MaxOpenConns: getEnvIntOrDefault("MYSQL_MAX_OPEN_CONNS", 100),
		MaxIdleConns: getEnvIntOrDefault("MYSQL_MAX_IDLE_CONNS", 10),
		LogLevel:     logger.Info,
	}
	
	// Initialize MySQL store
	mysqlStore, err := store.NewMySQLStore(mysqlConfig, slogger)
	if err != nil {
		slogger.Error("failed to initialize MySQL store", "error", err)
		log.Fatal(err)
	}
	defer mysqlStore.Close()
	
	// Initialize executor
	executor := engine.NewExecutor(plugin.GlobalRegistry(), 10, slogger)
	
	// Setup Gin router
	router := gin.Default()
	
	handlers := api.NewHandlers(mysqlStore, executor, slogger)
	
	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "src",
		})
	})
	
	// API routes
	apiGroup := router.Group("/api")
	{
		// Plugin management
		apiGroup.GET("/plugins", handlers.GetPlugins)
		
		// Workflow management
		apiGroup.POST("/workflows", handlers.RegisterWorkflow)
		apiGroup.GET("/workflows", handlers.ListWorkflows)
		apiGroup.GET("/workflows/:id", handlers.GetWorkflow)
		apiGroup.POST("/workflows/:id/execute", handlers.ExecuteWorkflow)
		
		// Execution history
		apiGroup.GET("/executions/:id", handlers.GetExecution)
	}
	
	// Log registered plugins
	plugins := plugin.List()
	slogger.Info("plugins registered", "count", len(plugins))
	for _, p := range plugins {
		slogger.Info("plugin", "id", p.ID, "description", p.Description)
	}
	
	// Start server
	port := getEnvOrDefault("PORT", "8080")
	
	slogger.Info("server listening", "port", port)
	if err := router.Run(":" + port); err != nil {
		slogger.Error("server failed to start", "error", err)
		log.Fatal(err)
	}
}

// Helper functions for environment variables
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intValue int
		if _, err := fmt.Sscanf(value, "%d", &intValue); err == nil {
			return intValue
		}
	}
	return defaultValue
}
```

### 4.14 go.mod

```go
module github.com/t-kawata/wfhub

go 1.23

require (
	github.com/Oudwins/zog v0.9.0
	github.com/gammazero/toposort v0.1.0
	github.com/gin-gonic/gin v1.10.0
	github.com/go-sql-driver/mysql v1.8.1
	github.com/heimdalr/dag v1.4.0
	gorm.io/driver/mysql v1.5.0
	gorm.io/gorm v1.25.0
)
```

### 4.15 examples/workflows/notify_slack.json

```json
{
  "id": "notify-slack-001",
  "name": "Notify Slack on Event",
  "description": "Receives an event, transforms data, and sends to Slack",
  "nodes": [
    {
      "id": "transform",
      "plugin_id": "transform.jsonmap",
      "config": {
        "mapping": {
          "user_name": "name",
          "user_email": "email"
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
      "from": "transform",
      "to": "send_slack"
    }
  ]
}
```

### 4.16 examples/workflows/multi_step.json

```json
{
  "id": "multi-step-001",
  "name": "Multi-Step Processing",
  "description": "Conditional branching with parallel execution",
  "nodes": [
    {
      "id": "check_condition",
      "plugin_id": "control.conditional",
      "config": {
        "true_output": {
          "message": "Condition is true"
        },
        "false_output": {
          "message": "Condition is false"
        }
      }
    },
    {
      "id": "send_webhook_a",
      "plugin_id": "sender.webhook",
      "config": {
        "url": "https://example.com/webhook-a",
        "method": "POST"
      }
    },
    {
      "id": "send_webhook_b",
      "plugin_id": "sender.webhook",
      "config": {
        "url": "https://example.com/webhook-b",
        "method": "POST"
      }
    }
  ],
  "edges": [
    {
      "from": "check_condition",
      "to": "send_webhook_a"
    },
    {
      "from": "check_condition",
      "to": "send_webhook_b"
    }
  ]
}
```

***

## 5. 階層的タスク定義（45チケット）

### Phase 1: プロジェクト基盤構築（10チケット）

#### T1.1 Goモジュール初期化
**目的**: プロジェクトのGoモジュールを作成し、基本的なディレクトリ構造を設定

**実装手順**:
1. プロジェクトディレクトリを作成: `mkdir src && cd src`
2. Goモジュールを初期化: `go mod init github.com/t-kawata/wfhub`
3. 以下のディレクトリを作成:
   ```bash
   mkdir -p pkg/engine pkg/plugin pkg/api pkg/store
   mkdir -p plugins/transform plugins/sender plugins/control
   mkdir -p examples/workflows tests docs migrations
   ```
4. `.gitignore`を作成:
   ```
   # Binaries
   *.exe
   *.exe~
   *.dll
   *.so
   *.dylib
   
   # Test files
   *.test
   *.out
   coverage.txt
   
   # IDE
   .idea/
   .vscode/
   *.swp
   *.swo
   *~
   
   # OS
   .DS_Store
   Thumbs.db
   ```

**受入条件**:
- `go mod init`が成功
- すべてのディレクトリが存在
- `.gitignore`が作成されている

***

#### T1.2 コア型定義の実装
**目的**: エンジンとプラグインの基本型を定義

**実装手順**:
1. `pkg/engine/types.go`に以下を実装:
   - `Event`構造体
   - `Workflow`構造体
   - `WorkflowNode`構造体
   - `WorkflowEdge`構造体
   - `ExecutionResult`構造体
   - `NodeResult`構造体
   - 各フィールドに完全なgodocコメントを記述

2. `pkg/plugin/types.go`に以下を実装:
   - `HandlerFunc`型定義
   - `Plugin`構造体
   - 各フィールドに完全なgodocコメントを記述

**受入条件**:
- `go build ./pkg/engine`が成功
- `go build ./pkg/plugin`が成功
- `godoc`コマンドですべての型のドキュメントが表示される

***

#### T1.3 プラグインレジストリの実装
**目的**: グローバルプラグインレジストリを実装

**実装手順**:
1. `pkg/plugin/registry.go`に以下を実装:
   - `globalRegistry` map変数
   - `registryMutex` RWMutex変数
   - `Register()`関数（panic処理含む）
   - `Get()`関数
   - `List()`関数
   - `GlobalRegistry()`関数

2. エラーケースの実装:
   - 空のIDでのRegisterは panic
   - 重複IDでのRegisterは panic

**受入条件**:
- `go build ./pkg/plugin`が成功
- 以下のテストケースが動作:
  ```go
  p := &Plugin{ID: "test.plugin", Handler: func(...) {...}}
  Register(p)
  retrieved, ok := Get("test.plugin")
  // retrieved == p && ok == true
  ```

***

#### T1.4 プラグインレジストリのテスト
**目的**: レジストリ機能の単体テストを作成

**実装手順**:
1. `pkg/plugin/registry_test.go`を作成
2. 以下のテストケースを実装:
   - `TestRegister_Success`: 正常な登録
   - `TestRegister_DuplicateID`: 重複ID時のpanic
   - `TestRegister_EmptyID`: 空ID時のpanic
   - `TestGet_Exists`: 存在するプラグインの取得
   - `TestGet_NotExists`: 存在しないプラグインの取得
   - `TestList`: 複数プラグインの一覧取得
   - `TestGlobalRegistry`: レジストリのコピー取得

**受入条件**:
- `go test ./pkg/plugin -v`がすべてPASS
- カバレッジが90%以上

***

#### T1.5 依存ライブラリのインストール
**目的**: 必要なライブラリをインストールし、go.modを完成させる

**実装手順**:
1. 以下のコマンドを実行:
   ```bash
   go get github.com/gin-gonic/gin@v1.10.0
   go get github.com/Oudwins/zog@v0.9.0
   go get github.com/heimdalr/dag@v1.4.0
   go get github.com/gammazero/toposort@v0.1.0
   go get github.com/go-sql-driver/mysql@v1.8.1
   go get gorm.io/gorm@v1.25.0
   go get gorm.io/driver/mysql@v1.5.0
   ```

2. `go mod tidy`を実行

3. `go.mod`の内容を確認:
   ```
   module github.com/t-kawata/wfhub
   
   go 1.23
   
   require (
       github.com/Oudwins/zog v0.9.0
       github.com/gammazero/toposort v0.1.0
       github.com/gin-gonic/gin v1.10.0
       github.com/go-sql-driver/mysql v1.8.1
       github.com/heimdalr/dag v1.4.0
       gorm.io/driver/mysql v1.5.0
       gorm.io/gorm v1.25.0
   )
   ```

**受入条件**:
- `go mod verify`が成功
- すべての依存関係が`go.mod`に記載されている
- `go.sum`が生成されている

***

#### T1.6 Zogバリデーションの基本実装
**目的**: Zogライブラリの使用方法を確認し、サンプルスキーマを作成

**実装手順**:
1. `pkg/plugin/validation_example_test.go`を作成
2. 以下のサンプルスキーマを実装:
   ```go
   func ExampleZogValidation() {
       // String schema
       stringSchema := z.String().Required().Min(1).Max(100)
       
       // Struct schema
       userSchema := z.Struct(z.Schema{
           "name":  z.String().Required(),
           "email": z.String().Required(),
           "age":   z.Int().Min(0).Max(150),
       })
       
       // Test validation
       input := map[string]interface{}{
           "name":  "John",
           "email": "john@example.com",
           "age":   30,
       }
       
       var parsed interface{}
       errs := userSchema.Parse(input, &parsed)
       if errs != nil {
           panic(errs)
       }
       
       fmt.Println("Validation successful")
   }
   ```

**受入条件**:
- `go test ./pkg/plugin -run ExampleZogValidation`が成功
- スキーマが正しくバリデーションを実行する

***

#### T1.7 DAGライブラリの基本実装
**目的**: heimdalr/dagとgammazero/toposortの使用方法を確認

**実装手順**:
1. `pkg/engine/dag_example_test.go`を作成
2. 以下のサンプルコードを実装:
   ```go
   func ExampleDAGCreation() {
       // Create DAG
       d := dag.NewDAG()
       
       // Add vertices
       v1, _ := d.AddVertex("node1")
       v2, _ := d.AddVertex("node2")
       v3, _ := d.AddVertex("node3")
       
       // Add edges (node1 -> node2 -> node3)
       _ = d.AddEdge(v1, v2)
       _ = d.AddEdge(v2, v3)
       
       // Test cycle detection
       err := d.AddEdge(v3, v1) // This should fail (creates cycle)
       if err != nil {
           fmt.Println("Cycle detected correctly")
       }
       
       // Test topological sort
       edges := []toposort.Edge{
           {From: "node1", To: "node2"},
           {From: "node2", To: "node3"},
       }
       sorted, _ := toposort.Toposort(edges)
       fmt.Printf("Sorted: %v\n", sorted)
   }
   ```

**受入条件**:
- `go test ./pkg/engine -run ExampleDAGCreation`が成功
- サイクル検出が正しく動作
- トポロジカルソートが正しい順序を返す

***

#### T1.8 ストアインターフェースの定義
**目的**: データストアのインターフェースを定義

**実装手順**:
1. `pkg/store/types.go`を作成
2. 以下のインターフェースを定義:
   - `WorkflowStore`インターフェース
     - `Save(wf *engine.Workflow) error`
     - `Get(id string) (*engine.Workflow, error)`
     - `Delete(id string) error`
     - `List() ([]*engine.Workflow, error)`
   
   - `ExecutionStore`インターフェース
     - `Save(result *engine.ExecutionResult) error`
     - `Get(id string) (*engine.ExecutionResult, error)`
     - `ListByWorkflow(workflowID string) ([]*engine.ExecutionResult, error)`

3. 各メソッドに完全なgodocコメントを記述

**受入条件**:
- `go build ./pkg/store`が成功
- インターフェースが正しく定義されている

***

#### T1.9 MySQLストアとモデルの実装
**目的**: GORMを使用したMySQLストアを実装してインターフェースを満たす

**実装手順**:
1. `migrations/001_initial_schema.sql`にテーブル定義SQLを実装（上記4.7.1参照）
2. `pkg/store/models.go`にGORMモデルを実装（上記4.7.2参照）:
   - `JSONMap`カスタム型
   - `JSONNodeArray`カスタム型
   - `JSONEdgeArray`カスタム型
   - `WorkflowModel`構造体
   - `ExecutionModel`構造体
   - `NodeResultModel`構造体
   - 各モデルの変換メソッド（`ToWorkflow()`, `FromWorkflow()`等）

3. `pkg/store/mysql.go`に完全なコードを実装（上記4.7.3参照）:
   - `MySQLConfig`構造体
   - `MySQLStore`構造体
   - `NewMySQLStore()`関数（接続プール設定含む）
   - `Save()`, `Get()`, `Delete()`, `List()`メソッド
   - `SaveExecution()`, `GetExecution()`, `ListExecutionsByWorkflow()`メソッド
   - トランザクション処理（`SaveExecution`内）

**受入条件**:
- `go build ./pkg/store`が成功
- すべてのインターフェースメソッドが実装されている
- テーブル定義SQLが実行可能

***

#### T1.10 MySQLストアのテスト
**目的**: MySQLStoreの単体テストを作成

**実装手順**:
1. テスト用MySQL環境を準備（Docker推奨）:
   ```bash
   docker run -d \
     --name mysql-test \
     -e MYSQL_ROOT_PASSWORD=test \
     -e MYSQL_DATABASE=workflow_engine_test \
     -p 3306:3306 \
     mysql:8.0
   ```

2. `pkg/store/mysql_test.go`を作成
3. 以下のテストケースを実装:
   ```go
   func TestMySQLStore_SaveAndGet_Workflow(t *testing.T) {
       // Test workflow save and retrieval
       store, cleanup := setupTestStore(t)
       defer cleanup()
       
       wf := &engine.Workflow{
           ID:   "test-wf-001",
           Name: "Test Workflow",
           Nodes: []engine.WorkflowNode{
               {ID: "node1", PluginID: "test.plugin"},
           },
           Edges: []engine.WorkflowEdge{},
           CreatedAt: time.Now(),
           UpdatedAt: time.Now(),
       }
       
       err := store.Save(wf)
       assert.NoError(t, err)
       
       retrieved, err := store.Get(wf.ID)
       assert.NoError(t, err)
       assert.Equal(t, wf.ID, retrieved.ID)
       assert.Equal(t, wf.Name, retrieved.Name)
   }
   
   func TestMySQLStore_Get_NotFound(t *testing.T) {
       // Test retrieving non-existent workflow
   }
   
   func TestMySQLStore_Delete_Workflow(t *testing.T) {
       // Test workflow deletion with CASCADE
   }
   
   func TestMySQLStore_List_Workflows(t *testing.T) {
       // Test listing all workflows
   }
   
   func TestMySQLStore_SaveAndGet_Execution(t *testing.T) {
       // Test execution result save and retrieval with node results
   }
   
   func TestMySQLStore_ListExecutionsByWorkflow(t *testing.T) {
       // Test listing executions by workflow ID
   }
   
   func TestMySQLStore_Transaction_Rollback(t *testing.T) {
       // Test transaction rollback on error
   }
   ```

4. テストヘルパー関数:
   ```go
   func setupTestStore(t *testing.T) (*MySQLStore, func()) {
       config := MySQLConfig{
           Host:     "localhost",
           Port:     3306,
           User:     "root",
           Password: "test",
           Database: "workflow_engine_test",
           MaxOpenConns: 10,
           MaxIdleConns: 2,
       }
       
       store, err := NewMySQLStore(config, nil)
       if err != nil {
           t.Fatalf("failed to create test store: %v", err)
       }
       
       // Run migrations
       sqlFile, _ := os.ReadFile("../../migrations/001_initial_schema.sql")
       store.db.Exec(string(sqlFile))
       
       cleanup := func() {
           store.db.Exec("DROP TABLE IF EXISTS node_results")
           store.db.Exec("DROP TABLE IF EXISTS executions")
           store.db.Exec("DROP TABLE IF EXISTS workflows")
           store.Close()
       }
       
       return store, cleanup
   }
   ```

**受入条件**:
- `go test ./pkg/store -v`がすべてPASS
- カバレッジが85%以上
- トランザクションが正しく動作（エラー時にロールバック）
- 外部キー制約が動作（CASCADE DELETE）

***

### Phase 2: ワークフローエンジン実装（10チケット）

#### T2.1 DAG構築機能の実装
**目的**: ワークフロー定義からDAGを構築する機能を実装

**実装手順**:
1. `pkg/engine/dag.go`に以下を実装:
   - `WorkflowDAG`構造体
   - `BuildDAG()`関数
     - ノードの存在確認
     - 頂点の追加
     - エッジの追加
     - サイクル検出（heimdalr/dagが自動検出）
   - エラーハンドリング（存在しないノードへの参照等）

2. エラーケースの実装:
   - 存在しないノードIDへのエッジ
   - サイクルを含むエッジ

**受入条件**:
- `go build ./pkg/engine`が成功
- 以下のテストケースが動作:
  ```go
  wf := &Workflow{
      Nodes: []WorkflowNode{{ID: "n1"}, {ID: "n2"}},
      Edges: []WorkflowEdge{{From: "n1", To: "n2"}},
  }
  dag, err := BuildDAG(wf)
  // err == nil && dag != nil
  ```

***

#### T2.2 DAG構築のテスト
**目的**: DAG構築機能の単体テストを作成

**実装手順**:
1. `pkg/engine/dag_test.go`を作成
2. 以下のテストケースを実装:
   - `TestBuildDAG_Success`: 正常なDAG構築
   - `TestBuildDAG_SingleNode`: 単一ノード
   - `TestBuildDAG_LinearChain`: 線形チェーン (A→B→C)
   - `TestBuildDAG_Diamond`: ダイアモンド型 (A→B,C→D)
   - `TestBuildDAG_CycleDetection`: サイクル検出 (A→B→A)
   - `TestBuildDAG_InvalidEdge`: 存在しないノードへのエッジ
   - `TestBuildDAG_SelfLoop`: 自己ループ検出 (A→A)

**受入条件**:
- `go test ./pkg/engine -run TestBuildDAG -v`がすべてPASS
- カバレッジが90%以上

***

#### T2.3 トポロジカルソートの実装
**目的**: DAGから実行順序を計算する機能を実装

**実装手順**:
1. `pkg/engine/dag.go`に以下を追加実装:
   - `TopologicalSort()`メソッド
     - 頂点ID→ノードIDマッピングの構築
     - エッジ情報の抽出
     - toposort.Toposort()の呼び出し
   - `GetDependencies()`メソッド
     - 指定ノードの依存関係取得

**受入条件**:
- 以下のテストケースが動作:
  ```go
  wf := &Workflow{
      Nodes: []WorkflowNode{{ID: "n1"}, {ID: "n2"}, {ID: "n3"}},
      Edges: []WorkflowEdge{{From: "n1", To: "n2"}, {From: "n2", To: "n3"}},
  }
  dag, _ := BuildDAG(wf)
  order, _ := dag.TopologicalSort()
  // order == []string{"n1", "n2", "n3"}
  ```

***

#### T2.4 トポロジカルソートのテスト
**目的**: ソート機能の単体テストを作成

**実装手順**:
1. `pkg/engine/dag_test.go`に以下を追加:
   - `TestTopologicalSort_Linear`: 線形順序
   - `TestTopologicalSort_Parallel`: 並列ノード (A→B,C 順序不定)
   - `TestTopologicalSort_Diamond`: ダイアモンド型
   - `TestTopologicalSort_Complex`: 複雑なグラフ
   - `TestGetDependencies_SingleLevel`: 1レベル依存
   - `TestGetDependencies_MultiLevel`: 多レベル依存

**受入条件**:
- `go test ./pkg/engine -run TestTopologicalSort -v`がすべてPASS
- カバレッジが90%以上

***

#### T2.5 エグゼキュータの基本構造実装
**目的**: ワークフロー実行エンジンの骨格を実装

**実装手順**:
1. `pkg/engine/executor.go`に以下を実装:
   - `Executor`構造体
   - `NewExecutor()`関数
   - `Execute()`メソッドの骨格
     - ExecutionIDの生成
     - ExecutionResultの初期化
     - ログ出力
     - DAG構築の呼び出し
     - トポロジカルソートの呼び出し
     - エラーハンドリング

2. ヘルパーメソッド:
   - `getNodeByID()`
   - `failExecution()`

**受入条件**:
- `go build ./pkg/engine`が成功
- 以下のテストケースが動作:
  ```go
  executor := NewExecutor(pluginRegistry, 10, logger)
  wf := &Workflow{...}
  result, err := executor.Execute(ctx, wf, initialData)
  // result.ExecutionID != ""
  ```

***

#### T2.6 ノード実行ロジックの実装
**目的**: 個別ノードの実行ロジックを実装

**実装手順**:
1. `pkg/engine/executor.go`に以下を追加実装:
   - `collectInput()`メソッド
     - エッジからの入力データ収集
     - 初期入力データの使用（エッジがない場合）
     - Configのマージ
   
   - `Execute()`内のノード実行ロジック:
     - プラグイン取得
     - 入力データ収集
     - 入力バリデーション（Zog）
     - ハンドラ実行
     - panic recovery
     - 出力バリデーション（Zog）
     - 結果の記録

2. ヘルパーメソッド:
   - `recordResult()`
   - `setError()`

**受入条件**:
- `go build ./pkg/engine`が成功
- 単一ノードのワークフローが実行可能

***

#### T2.7 並列実行の実装
**目的**: 依存関係のないノードを並列実行する機能を実装

**実装手順**:
1. `pkg/engine/executor.go`の`Execute()`を並列実行対応に実装:
   - goroutineによる各ノードの起動
   - `sync.WaitGroup`による完了待機
   - `sync.Mutex`による共有状態の保護
   - チャネルによる依存関係の同期
   - セマフォによる並列度制御（maxWorkers）

2. 並列実行の同期:
   - `nodeDone` map（完了シグナル）
   - 依存ノードの完了待機
   - コンテキストキャンセル対応
   - fail-fast エラーハンドリング

**受入条件**:
- 並列ノードが同時に実行される
- 依存関係が正しく守られる
- maxWorkersが並列度を制限する

***

#### T2.8 エグゼキュータの完全実装
**目的**: executor.goを完成させる

**実装手順**:
1. 上記4.5の完全なコードを実装
2. すべてのエラーハンドリングを実装:
   - プラグイン未登録エラー
   - バリデーションエラー
   - ハンドラパニック
   - コンテキストキャンセル

3. ログ出力:
   - 実行開始/終了
   - ノード実行完了
   - エラー詳細

**受入条件**:
- `go build ./pkg/engine`が成功
- 複雑なワークフロー（10ノード、並列実行）が動作

***

#### T2.9 エグゼキュータのテスト（基本）
**目的**: エグゼキュータの基本テストを作成

**実装手順**:
1. `pkg/engine/executor_test.go`を作成
2. テスト用プラグインを定義:
   ```go
   func createTestPlugin(id string) *plugin.Plugin {
       return &plugin.Plugin{
           ID: id,
           Handler: func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
               return map[string]interface{}{"result": "ok"}, nil
           },
       }
   }
   ```

3. 以下のテストケースを実装:
   - `TestExecutor_SingleNode`: 単一ノード実行
   - `TestExecutor_LinearChain`: 線形チェーン実行
   - `TestExecutor_PluginNotFound`: プラグイン未登録エラー
   - `TestExecutor_HandlerError`: ハンドラエラー
   - `TestExecutor_ContextCancellation`: コンテキストキャンセル

**受入条件**:
- `go test ./pkg/engine -run TestExecutor -v`がすべてPASS
- カバレッジが80%以上

***

#### T2.10 エグゼキュータのテスト（並列実行）
**目的**: 並列実行のテストを作成

**実装手順**:
1. `pkg/engine/executor_test.go`に以下を追加:
   - `TestExecutor_ParallelNodes`: 並列ノード実行
   - `TestExecutor_Diamond`: ダイアモンド型実行
   - `TestExecutor_MaxWorkers`: 並列度制限のテスト
   - `TestExecutor_DataFlow`: データフロー検証
   - `TestExecutor_FailFast`: エラー時の即座停止

2. 並列実行の検証:
   ```go
   func TestExecutor_ParallelNodes(t *testing.T) {
       var mu sync.Mutex
       execTimes := make(map[string]time.Time)
       
       plugin := &plugin.Plugin{
           ID: "test",
           Handler: func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
               mu.Lock()
               execTimes[input["node_id"].(string)] = time.Now()
               mu.Unlock()
               time.Sleep(100 * time.Millisecond)
               return map[string]interface{}{"result": "ok"}, nil
           },
       }
       
       // A → B, C (B and C should execute in parallel)
       // Verify that B and C start within 50ms of each other
   }
   ```

**受入条件**:
- `go test ./pkg/engine -run TestExecutor_Parallel -v`がすべてPASS
- 並列実行が正しく動作する
- 依存関係が守られる

***

### Phase 3: プラグイン実装（10チケット）

#### T3.1 transform.jsonmapプラグインの実装
**目的**: JSONフィールドマッピングプラグインを実装

**実装手順**:
1. `plugins/transform/jsonmap.go`に上記4.9の完全なコードを実装:
   - Zogスキーマ定義（input/output）
   - `handleJSONMap()`関数
   - `init()`でのプラグイン登録
   - エラーハンドリング

**受入条件**:
- `go build ./plugins/transform`が成功
- プラグインがグローバルレジストリに登録される

***

#### T3.2 transform.jsonmapのテスト
**目的**: jsonmapプラグインの単体テストを作成

**実装手順**:
1. `plugins/transform/jsonmap_test.go`を作成
2. 以下のテストケースを実装:
   - `TestJSONMap_Success`: 正常なマッピング
   - `TestJSONMap_PartialMapping`: 一部のフィールドのみマッピング
   - `TestJSONMap_UnmappedFields`: マッピングされないフィールドの保持
   - `TestJSONMap_EmptyMapping`: 空のマッピング
   - `TestJSONMap_InvalidInput`: 不正な入力データ

**受入条件**:
- `go test ./plugins/transform -v`がすべてPASS
- カバレッジが90%以上

***

#### T3.3 sender.slackプラグインの実装
**目的**: Slack送信プラグインを実装

**実装手順**:
1. `plugins/sender/slack.go`に上記4.10の完全なコードを実装:
   - Zogスキーマ定義
   - `handleSlack()`関数
   - HTTP POSTリクエスト処理
   - エラーハンドリング

**受入条件**:
- `go build ./plugins/sender`が成功
- プラグインがグローバルレジストリに登録される

***

#### T3.4 sender.slackのテスト
**目的**: Slackプラグインの単体テストを作成

**実装手順**:
1. `plugins/sender/slack_test.go`を作成
2. HTTPモックサーバーを使用したテスト:
   ```go
   func TestSlack_Success(t *testing.T) {
       // Create mock server
       server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
           assert.Equal(t, "POST", r.Method)
           assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
           
           var body map[string]interface{}
           json.NewDecoder(r.Body).Decode(&body)
           assert.Equal(t, "Test message", body["text"])
           
           w.WriteHeader(http.StatusOK)
       }))
       defer server.Close()
       
       input := map[string]interface{}{
           "webhook_url": server.URL,
           "text":        "Test message",
       }
       
       output, err := handleSlack(context.Background(), input)
       assert.NoError(t, err)
       assert.Equal(t, "sent", output["status"])
   }
   ```

3. 以下のテストケースを実装:
   - `TestSlack_Success`: 正常送信
   - `TestSlack_HTTPError`: HTTPエラー
   - `TestSlack_InvalidInput`: 不正な入力
   - `TestSlack_ContextCancellation`: コンテキストキャンセル

**受入条件**:
- `go test ./plugins/sender -run TestSlack -v`がすべてPASS
- カバレッジが85%以上

***

#### T3.5 sender.webhookプラグインの実装
**目的**: 汎用Webhook送信プラグインを実装

**実装手順**:
1. `plugins/sender/webhook.go`に上記4.11の完全なコードを実装:
   - 複数HTTPメソッド対応（GET, POST, PUT, DELETE）
   - カスタムヘッダー対応
   - JSONボディのエンコード

**受入条件**:
- `go build ./plugins/sender`が成功
- プラグインがグローバルレジストリに登録される

***

#### T3.6 sender.webhookのテスト
**目的**: Webhookプラグインの単体テストを作成

**実装手順**:
1. `plugins/sender/webhook_test.go`を作成
2. 以下のテストケースを実装:
   - `TestWebhook_POST`: POST送信
   - `TestWebhook_GET`: GET送信
   - `TestWebhook_CustomHeaders`: カスタムヘッダー
   - `TestWebhook_WithBody`: リクエストボディ
   - `TestWebhook_WithoutBody`: ボディなし
   - `TestWebhook_InvalidMethod`: 不正なメソッド

**受入条件**:
- `go test ./plugins/sender -run TestWebhook -v`がすべてPASS
- カバレッジが85%以上

***

#### T3.7 control.conditionalプラグインの実装
**目的**: 条件分岐プラグインを実装

**実装手順**:
1. `plugins/control/conditional.go`に上記4.12の完全なコードを実装:
   - boolean条件による分岐
   - true_output/false_outputの選択

**受入条件**:
- `go build ./plugins/control`が成功
- プラグインがグローバルレジストリに登録される

***

#### T3.8 control.conditionalのテスト
**目的**: 条件分岐プラグインの単体テストを作成

**実装手順**:
1. `plugins/control/conditional_test.go`を作成
2. 以下のテストケースを実装:
   - `TestConditional_True`: 条件がtrue
   - `TestConditional_False`: 条件がfalse
   - `TestConditional_ComplexOutput`: 複雑なoutputオブジェクト
   - `TestConditional_MissingOutput`: outputが欠損
   - `TestConditional_InvalidCondition`: conditionが非boolean

**受入条件**:
- `go test ./plugins/control -v`がすべてPASS
- カバレッジが90%以上

***

#### T3.9 プラグインのバリデーション統合テスト
**目的**: すべてのプラグインのバリデーションをテスト

**実装手順**:
1. `plugins/validation_integration_test.go`を作成
2. すべてのプラグインについて:
   - InputSchemaのバリデーション成功/失敗
   - OutputSchemaのバリデーション成功/失敗
   - エッジケース（null, 空文字列等）

**受入条件**:
- `go test ./plugins/... -run Integration -v`がすべてPASS

***

#### T3.10 プラグイン統合の動作確認
**目的**: すべてのプラグインがエグゼキュータで動作することを確認

**実装手順**:
1. `tests/plugin_integration_test.go`を作成
2. 各プラグインを使用するワークフローを実行:
   ```go
   func TestPluginIntegration_AllPlugins(t *testing.T) {
       // Workflow: transform.jsonmap → sender.webhook
       wf := &engine.Workflow{
           Nodes: []engine.WorkflowNode{
               {ID: "transform", PluginID: "transform.jsonmap", Config: {...}},
               {ID: "send", PluginID: "sender.webhook", Config: {...}},
           },
           Edges: []engine.WorkflowEdge{
               {From: "transform", To: "send"},
           },
       }
       
       executor := engine.NewExecutor(plugin.GlobalRegistry(), 10, nil)
       result, err := executor.Execute(ctx, wf, initialData)
       assert.NoError(t, err)
       assert.Equal(t, "completed", result.Status)
   }
   ```

**受入条件**:
- `go test ./tests -run PluginIntegration -v`がすべてPASS

***

### Phase 4: HTTP API実装（10チケット）

#### T4.1 APIハンドラの基本構造実装
**目的**: Ginハンドラの骨格を実装

**実装手順**:
1. `pkg/api/handlers.go`に以下を実装:
   - `Handlers`構造体
   - `NewHandlers()`関数
   - 各ハンドラ関数のスタブ:
     - `RegisterWorkflow()`
     - `GetWorkflow()`
     - `ListWorkflows()`
     - `ExecuteWorkflow()`
     - `GetExecution()`
     - `GetPlugins()`

**受入条件**:
- `go build ./pkg/api`が成功
- 各ハンドラ関数が定義されている

***

#### T4.2 ワークフロー登録APIの実装
**目的**: POST /api/workflowsを実装

**実装手順**:
1. `RegisterWorkflow()`を完全実装（上記4.8参照）:
   - JSONパース
   - バリデーション（ID必須、ノード必須）
   - タイムスタンプ設定
   - ストアへの保存
   - エラーハンドリング

**受入条件**:
- 正常なワークフローが登録できる
- 不正なJSONでエラーが返る
- 必須フィールド欠損でエラーが返る

***

#### T4.3 ワークフロー取得APIの実装
**目的**: GET /api/workflows/:idとGET /api/workflowsを実装

**実装手順**:
1. `GetWorkflow()`を完全実装
2. `ListWorkflows()`を完全実装

**受入条件**:
- 存在するワークフローが取得できる
- 存在しないIDで404が返る
- 一覧取得が動作する

***

#### T4.4 ワークフロー実行APIの実装
**目的**: POST /api/workflows/:id/executeを実装

**実装手順**:
1. `ExecuteWorkflow()`を完全実装（上記4.8参照）:
   - ワークフロー取得
   - イベントJSONパース
   - エグゼキュータ呼び出し（タイムアウト設定）
   - 実行結果の保存
   - エラーハンドリング

**受入条件**:
- ワークフローが実行される
- 実行結果がデータベースに保存される
- タイムアウトが動作する

***

#### T4.5 実行履歴取得APIの実装
**目的**: GET /api/executions/:idを実装

**実装手順**:
1. `GetExecution()`を完全実装

**受入条件**:
- 実行結果が取得できる
- NodeResultsが含まれる
- 存在しないIDで404が返る

***

#### T4.6 プラグイン一覧APIの実装
**目的**: GET /api/pluginsを実装

**実装手順**:
1. `GetPlugins()`を完全実装（上記4.8参照）:
   - plugin.List()の呼び出し
   - プラグイン情報の整形

**受入条件**:
- すべてのプラグインが取得できる
- スキーマの有無が表示される

***

#### T4.7 APIハンドラのテスト
**目的**: APIハンドラの単体テストを作成

**実装手順**:
1. `pkg/api/handlers_test.go`を作成
2. 以下のテストケースを実装:
   ```go
   func TestRegisterWorkflow_Success(t *testing.T) {
       store := setupTestStore(t)
       handlers := NewHandlers(store, mockExecutor, nil)
       
       router := gin.New()
       router.POST("/api/workflows", handlers.RegisterWorkflow)
       
       wf := engine.Workflow{ID: "test", Name: "Test", Nodes: []WorkflowNode{{ID: "n1", PluginID: "test"}}}
       body, _ := json.Marshal(wf)
       
       req := httptest.NewRequest("POST", "/api/workflows", bytes.NewReader(body))
       req.Header.Set("Content-Type", "application/json")
       w := httptest.NewRecorder()
       
       router.ServeHTTP(w, req)
       
       assert.Equal(t, http.StatusCreated, w.Code)
   }
   ```

3. 各エンドポイントのテスト:
   - 正常系
   - エラー系（バリデーション、Not Found等）

**受入条件**:
- `go test ./pkg/api -v`がすべてPASS
- カバレッジが80%以上

***

#### T4.8 ミドルウェアの実装
**目的**: エラーハンドリングミドルウェアを実装

**実装手順**:
1. `pkg/api/middleware.go`を作成
2. 以下を実装:
   ```go
   func ErrorHandler() gin.HandlerFunc {
       return func(c *gin.Context) {
           c.Next()
           
           if len(c.Errors) > 0 {
               err := c.Errors.Last()
               c.JSON(http.StatusInternalServerError, gin.H{
                   "error": err.Error(),
               })
           }
       }
   }
   
   func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
       return func(c *gin.Context) {
           start := time.Now()
           path := c.Request.URL.Path
           
           c.Next()
           
           logger.Info("request",
               "method", c.Request.Method,
               "path", path,
               "status", c.Writer.Status(),
               "duration_ms", time.Since(start).Milliseconds(),
           )
       }
   }
   ```

**受入条件**:
- `go build ./pkg/api`が成功
- ミドルウェアが動作する

***

#### T4.9 main.goの実装
**目的**: アプリケーションエントリーポイントを実装

**実装手順**:
1. `main.go`に上記4.13の完全なコードを実装:
   - 環境変数からの設定読み込み
   - MySQLStore初期化
   - Executor初期化
   - Ginルーター設定
   - ルート登録
   - サーバー起動

2. 環境変数:
   - `MYSQL_HOST`
   - `MYSQL_PORT`
   - `MYSQL_USER`
   - `MYSQL_PASSWORD`
   - `MYSQL_DATABASE`
   - `PORT`

**受入条件**:
- `make build`が成功
- `./dist`にバイナリが生成される
- `./dist/wfhub-0.0.1`（または環境に合わせたバイナリ名）でサーバーが起動
- ヘルスチェック`GET /health`が動作

***

#### T4.10 統合テストの作成
**目的**: 完全なE2Eテストを作成

**実装手順**:
1. `tests/integration_test.go`を作成
2. 以下のシナリオをテスト:
   ```go
   func TestIntegration_CompleteWorkflow(t *testing.T) {
       // 1. Start server
       // 2. Register workflow (POST /api/workflows)
       // 3. Execute workflow (POST /api/workflows/:id/execute)
       // 4. Get execution result (GET /api/executions/:id)
       // 5. Verify node results in database
       // 6. List workflows (GET /api/workflows)
   }
   ```

**受入条件**:
- `go test ./tests -run Integration -v`がPASS
- すべてのAPIエンドポイントが連携動作

***

### Phase 5: ドキュメントと仕上げ（5チケット）

#### T5.1 README.mdの作成
**目的**: プロジェクトのREADMEを作成

**実装手順**:
1. `README.md`を作成し、以下を記述:
   - プロジェクト概要
   - 特徴
   - クイックスタート
   - 環境変数
   - ビルド方法
   - サンプルワークフロー
   - ライセンス

**受入条件**:
- READMEが完成している
- クイックスタートが実行可能

***

#### T5.2 ARCHITECTURE.mdの作成
**目的**: アーキテクチャドキュメントを作成

**実装手順**:
1. `docs/ARCHITECTURE.md`を作成:
   - システム構成図
   - データフロー
   - コンポーネント説明
   - DAG実行モデル
   - 並列実行の仕組み

**受入条件**:
- ドキュメントが完成している

***

#### T5.3 PLUGIN_DEVELOPMENT.mdの作成
**目的**: プラグイン開発ガイドを作成

**実装手順**:
1. `docs/PLUGIN_DEVELOPMENT.md`を作成:
   - プラグインの構造
   - Zogスキーマの定義方法
   - ハンドラ関数の実装
   - テストの書き方
   - サンプルプラグイン

**受入条件**:
- ガイドに従って新規プラグインが作成できる

***

#### T5.4 API_REFERENCE.mdの作成
**目的**: APIリファレンスを作成

**実装手順**:
1. `docs/API_REFERENCE.md`を作成:
   - すべてのエンドポイント
   - リクエスト/レスポンス例
   - エラーコード
   - curlコマンド例

**受入条件**:
- ドキュメントが完成している
- すべてのエンドポイントが記載されている

***

#### T5.5 DATABASE_SCHEMA.mdとサンプルの作成
**目的**: データベーススキーマドキュメントとサンプルワークフローを作成

**実装手順**:
1. `docs/DATABASE_SCHEMA.md`を作成:
   - テーブル定義の説明
   - リレーションシップ図
   - インデックス戦略
   - マイグレーション手順

2. `examples/workflows/`にサンプル追加:
   - `notify_slack.json`（上記4.15）
   - `multi_step.json`（上記4.16）
   - その他の実用例

**受入条件**:
- ドキュメントが完成
- サンプルが実行可能

***

## 6. 実装順序と検証基準

### 6.1 実装順序

各Phaseは順番に実装し、前のPhaseが完了してから次に進みます：

1. **Phase 1** (T1.1-T1.10): プロジェクト基盤とMySQL永続化
2. **Phase 2** (T2.1-T2.10): ワークフローエンジンコア
3. **Phase 3** (T3.1-T3.10): プラグイン実装
4. **Phase 4** (T4.1-T4.10): HTTP API実装
5. **Phase 5** (T5.1-T5.5): ドキュメント整備

### 6.2 検証基準

各チケット完了時に以下を確認：

1. **ビルド成功**: `make build`がエラーなし（`./dist`にバイナリ生成）
2. **テスト成功**: `go test ./... -v`がすべてPASS
3. **カバレッジ**: 指定されたカバレッジ基準を満たす
4. **Lint通過**: `golangci-lint run`がエラーなし（推奨）
5. **受入条件**: チケットの受入条件をすべて満たす

### 6.3 全体検証

全チケット完了後に以下を検証：

1. **統合テスト**: `go test ./tests -v`がすべてPASS
2. **E2Eテスト**: 実際のMySQLを使用した動作確認
3. **パフォーマンステスト**: 10ノードDAGを1秒以内に実行
4. **ドキュメント**: READMEの手順で実際に動作する
5. **サンプル**: examples/のワークフローが実行可能

### 6.4 デプロイ前チェックリスト

- [ ] すべてのテストがPASS
- [ ] カバレッジが80%以上
- [ ] ドキュメントが完成
- [ ] サンプルワークフローが動作
- [ ] MySQLマイグレーションが実行可能
- [ ] 環境変数が文書化されている
- [ ] エラーハンドリングが適切
- [ ] ログ出力が適切
- [ ] セキュリティレビュー完了（SQL injection対策等）

***

## 7. 追加の技術的注意事項

### 7.1 MySQL接続管理

- 接続プールを適切に設定（MaxOpenConns: 100, MaxIdleConns: 10）
- コネクションタイムアウトの設定
- 定期的なコネクションのping
- graceful shutdownでの接続クローズ

### 7.2 トランザクション管理

- `SaveExecution()`は必ずトランザクション内で実行
- エラー時は自動ロールバック
- 長時間トランザクションの回避

### 7.3 パフォーマンス最適化

- JSON型フィールドのインデックス作成（MySQL 8.0の機能）
- 不要なPreloadの削減
- バッチ処理での一括保存
- 適切なページネーション実装（将来）

### 7.4 セキュリティ

- SQL injectionの防止（GORMのパラメータ化クエリ使用）
- 環境変数からの機密情報読み込み
- HTTPSの使用（本番環境）
- APIレート制限（将来）
