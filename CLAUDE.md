# CLAUDE.md

## プロジェクト概要

`jimaoka/aws-rdb-iac` リポジトリの RDS/Aurora クラスタ定義を REST API で管理するための Go アプリケーション。API リクエストから HCL ファイルを生成・変更し、GitHub に PR を作成する。Vue.js ベースの Web UI からクラスタの一覧・詳細表示、新規作成・編集・削除（PR 作成）を操作できる。

## ビルド・テスト

```bash
make build          # go build -o bin/server ./cmd/server
make test           # go test ./... -v
make run            # ビルド＋起動（要 GITHUB_TOKEN 環境変数）
make web-install    # cd web && npm install
make web-dev        # cd web && npm run dev（Vite 開発サーバー、port 5173）
make web-build      # cd web && npm run build（web/dist/ に出力）
```

## ディレクトリ構成

### バックエンド（Go）

- `cmd/server/main.go` — エントリポイント。Echo サーバー起動、DI、ルーティング
- `internal/config/` — 環境変数読み込み
- `internal/domain/` — `ClusterType`（3 種）、`ClusterSummary`、`ClusterDetail`、`AppError`
- `internal/handler/` — HTTP ハンドラ、リクエスト/レスポンス DTO、バリデーション、エラーハンドラ
- `internal/service/` — ビジネスロジック。GitHub クライアントと HCL エンジンを統合
- `internal/github/` — `GitHubClient` インターフェース + Git Data API 実装
- `internal/hcl/` — `hclwrite` による HCL 生成・パース。テストあり
- `testdata/` — `aws-rdb-iac` リポジトリからコピーしたゴールデン HCL ファイル

### フロントエンド（Vue.js）

- `web/src/main.ts` — エントリポイント。Vue + Router 初期化
- `web/src/App.vue` — ルートコンポーネント（ヘッダー・通知・RouterView）
- `web/src/router/` — SPA ルーティング（5 ルート）
- `web/src/api/` — Axios クライアント + 全 API 関数（`client.ts`, `clusters.ts`）
- `web/src/types/` — Go レスポンスに対応する TypeScript 型定義
- `web/src/composables/` — `useNotification`（トースト通知）、`useClusterForm`（タイプ別フィールド定義・バリデーション）
- `web/src/components/` — 共通コンポーネント（`ClusterTable`, `ClusterForm`, `ConfirmDialog` 等）
- `web/src/pages/` — ページコンポーネント（一覧・詳細・作成・編集・404）

## コーディング規約

### バックエンド（Go）

- Go 標準のプロジェクトレイアウト（`cmd/` + `internal/`）
- パッケージ間の依存方向: `handler → service → github, hcl → domain`
- `domain` パッケージは外部依存なし
- GitHub API 操作は `GitHubClient` インターフェースを経由（テスタビリティ確保）
- エラーは `domain.AppError` で型付き。HTTP ステータスは `handler/response.go` でマッピング

### フロントエンド（Vue.js）

- Vue 3 + Composition API + TypeScript + Vite
- CSS のみ（UI フレームワークなし）。グローバルスタイルは `main.css`、コンポーネント固有は `<style scoped>`
- API 関数は `src/api/clusters.ts` に集約。型は `src/types/cluster.ts` で Go レスポンスと対応
- `useClusterForm` composable でタイプ別フィールド定義を管理。フォームの動的生成と PATCH 差分計算を担当
- 開発時は Vite Dev Proxy で `/api` を Go サーバー（port 8080）にプロキシ

## クラスタタイプと対応

| type 値 | 識別子キー | インスタンスクラスキー | モジュールパス |
|---------|-----------|---------------------|--------------|
| `aurora-mysql` | `cluster_identifier` | `db_cluster_instance_class` | `../../modules/aurora-mysql` |
| `rds-mysql-cluster` | `cluster_identifier` | `db_cluster_instance_class` | `../../modules/rds-mysql-cluster` |
| `rds-mysql-instance` | `db_identifier` | `instance_class` | `../../modules/rds-mysql-instance` |

## HCL 生成の重要ポイント

- `region` は `var.aws_region` として `SetAttributeTraversal` で設定
- `db_parameters = []` は `SetAttributeRaw` でトークン直接指定（cty の空リスト → `tolist([])` になるのを防ぐ）
- 属性順序はタイプごとに固定（`generator.go` の `writeXxxAttrs` 関数を参照）
- テストは `testdata/` のゴールデンファイルと生成結果を比較する round-trip 方式

## API エンドポイント

| Method | Path | 説明 |
|--------|------|------|
| GET | `/api/v1/health` | ヘルスチェック |
| GET | `/api/v1/clusters` | 一覧（`?type=` フィルタ対応） |
| GET | `/api/v1/clusters/:type/:identifier` | 詳細 |
| POST | `/api/v1/clusters` | 作成 → PR |
| PATCH | `/api/v1/clusters/:type/:identifier` | 更新 → PR |
| DELETE | `/api/v1/clusters/:type/:identifier` | 削除 → PR |

## Web UI ページ構成

| Path | ページ | 説明 |
|------|--------|------|
| `/` | ClusterListPage | 一覧表示、type フィルタ、新規作成ボタン |
| `/clusters/new` | ClusterCreatePage | タイプ選択＋パラメータ入力フォーム → PR 作成 |
| `/clusters/:type/:identifier` | ClusterDetailPage | パラメータ表示、編集・削除ボタン |
| `/clusters/:type/:identifier/edit` | ClusterEditPage | 変更パラメータのみ PATCH → PR 作成 |
| `/:pathMatch(.*)*` | NotFoundPage | 404 |

## 対象リポジトリ（aws-rdb-iac）との関係

本アプリは `aws-rdb-iac` リポジトリの以下のファイルを操作する:

- `{type}/{identifier}/main.tf` — モジュール呼び出し（生成・更新・削除）
- `{type}/{identifier}/terragrunt.hcl` — 固定内容（`include "root"` のみ。生成・削除）
- `modules/{type}/` — 参照のみ（変更しない）
