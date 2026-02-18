# aws-rdb-iac-console

`jimaoka/aws-rdb-iac` リポジトリで Terraform/Terragrunt により管理されている RDS for MySQL / Aurora MySQL クラスタを REST API から管理するための Go アプリケーション。

API リクエストを受けて対象クラスタの HCL ファイル（`main.tf` / `terragrunt.hcl`）を生成・変更し、GitHub 上に Pull Request を作成する。Vue.js ベースの Web UI を同梱しており、ブラウザからクラスタの一覧・詳細表示、新規作成・編集・削除を操作できる。

## 技術スタック

### バックエンド

- Go + Echo v4
- hashicorp/hcl/v2 (hclwrite) — HCL 生成・パース
- google/go-github/v60 — GitHub API (Git Data API)

### フロントエンド

- Vue 3 + Composition API + TypeScript
- Vite（ビルド・開発サーバー）
- Vue Router（SPA ルーティング）
- Axios（HTTP クライアント）

## セットアップ

```bash
cp .env.example .env
# .env を編集して GITHUB_TOKEN を設定（repo スコープが必要）
```

### 環境変数

| 変数名 | 説明 | デフォルト |
|--------|------|-----------|
| `PORT` | サーバーポート | `8080` |
| `GITHUB_TOKEN` | GitHub Personal Access Token（必須） | — |
| `GITHUB_OWNER` | リポジトリオーナー | `jimaoka` |
| `GITHUB_REPO` | リポジトリ名 | `aws-rdb-iac` |
| `GITHUB_BASE_BRANCH` | ベースブランチ | `main` |

## ビルド・実行

```bash
# バックエンド
make build          # go build
make run            # ビルド＋起動（port 8080）
make test           # go test

# フロントエンド
make web-install    # npm install
make web-dev        # Vite 開発サーバー（port 5173）
make web-build      # プロダクションビルド → web/dist/
```

### 開発時の起動方法

ターミナルを 2 つ開き、それぞれで以下を実行する:

```bash
# ターミナル 1: Go API サーバー
make run

# ターミナル 2: Vite 開発サーバー
make web-dev
```

ブラウザで `http://localhost:5173` を開く。Vite Dev Proxy により `/api` へのリクエストは自動的に Go サーバー（port 8080）に転送される。

## API エンドポイント

### ヘルスチェック

```
GET /api/v1/health
```

### クラスタ一覧取得

```
GET /api/v1/clusters
GET /api/v1/clusters?type=aurora-mysql
```

type の値: `aurora-mysql`, `rds-mysql-cluster`, `rds-mysql-instance`

### クラスタ詳細取得

```
GET /api/v1/clusters/:type/:identifier
```

### クラスタ新規作成（PR 作成）

```
POST /api/v1/clusters
```

```json
{
  "type": "aurora-mysql",
  "identifier": "aurora-test002",
  "params": {
    "db_subnet_group_name": "shared-dev-rds-db-subnet-group",
    "db_cluster_instance_class": "db.t4g.medium",
    "engine_version": "8.0.mysql_aurora.3.10.3",
    "read_replica_count": 1,
    "deletion_protection": false,
    "backup_retention_period": 1,
    "preferred_backup_window": "18:00-19:00",
    "preferred_maintenance_window": "sun:19:00-sun:20:00",
    "backtrack_window": 0,
    "db_parameters": []
  }
}
```

タイプ別の必須パラメータ:

| パラメータ | aurora-mysql | rds-mysql-cluster | rds-mysql-instance |
|-----------|:-----------:|:-----------------:|:------------------:|
| `db_subnet_group_name` | o | o | o |
| `engine_version` | o | o | o |
| `db_cluster_instance_class` | o | o | — |
| `instance_class` | — | — | o |
| `allocated_storage` | — | o | o |

### パラメータ変更（PR 作成）

```
PATCH /api/v1/clusters/:type/:identifier
```

```json
{
  "params": {
    "engine_version": "8.0.mysql_aurora.3.10.4",
    "read_replica_count": 2
  }
}
```

変更したいパラメータのみ指定する。既存の値はそのまま維持される。

### クラスタ削除（PR 作成）

```
DELETE /api/v1/clusters/:type/:identifier
```

## アーキテクチャ

```
cmd/server/main.go          エントリポイント・DI・ルーティング
internal/
  config/                    環境変数からの設定読み込み
  domain/                    ドメイン型・エラー型
  handler/                   HTTP ハンドラ・リクエスト/レスポンス DTO
  service/                   ビジネスロジック（GitHub + HCL 統合）
  github/                    GitHub API クライアント（Git Data API）
  hcl/                       HCL 生成（hclwrite）・パース
testdata/                    テスト用ゴールデンファイル
web/
  src/
    api/                     Axios クライアント・API 関数
    types/                   TypeScript 型定義（Go レスポンス対応）
    composables/             通知・フォーム状態管理
    components/              共通 UI コンポーネント
    pages/                   ページコンポーネント（一覧・詳細・作成・編集・404）
    router/                  Vue Router 設定
    assets/                  CSS
```

### 処理フロー（Create の例）

1. リクエストバリデーション（タイプ別必須パラメータ）
2. GitHub API で既存クラスタの存在チェック
3. `hclwrite` で `main.tf` と `terragrunt.hcl` を生成
4. Git Data API でブランチ作成 → ツリー作成 → コミット → PR 作成
5. PR の URL をレスポンスとして返却

## Web UI

| Path | 画面 | 説明 |
|------|------|------|
| `/` | クラスタ一覧 | type フィルタ付きテーブル。各行から詳細ページへ遷移 |
| `/clusters/new` | 新規作成 | タイプ選択でフォームフィールドが動的に切り替わる |
| `/clusters/:type/:identifier` | 詳細 | パラメータ一覧表示、編集・削除ボタン |
| `/clusters/:type/:identifier/edit` | 編集 | 変更箇所のみ PATCH で送信 |

操作（作成・編集・削除）成功時は PR のリンク（番号・ブランチ名）がバナーで表示される。
