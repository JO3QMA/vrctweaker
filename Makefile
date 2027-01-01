# vrchat-tweaker Makefile
# フルビルド、front/backendビルド、lint、fmt、test、e2e を実行

LEFTHOOK_VERSION ?= v2.1.12
GOVULNCHECK_VERSION ?= v1.10.0
GO_MOD_VERSION ?= $(shell awk '/^go /{print $$2; exit}' go.mod)
WAILS_VERSION ?= $(shell tr -d ' \n\r' < var/wails-cli-version)

export PATH := $(shell go env GOPATH)/bin:$(PATH)

.PHONY: all build build-native build-windows build-front build-back dev-wails ensure-wails lint fmt test test-e2e setup-e2e setup-hooks link-var clean help package-windows release-zip audit audit-back audit-front

RELEASE_DIST ?= dist

# デフォルトターゲット
all: build

# --- ビルド ---

## フルビルド（native + Windows、Wails アプリ全体）
## Linux/WSL から Windows クロスコンパイルには mingw-w64 が必要
build: build-native build-windows

## Wails CLI（未インストールまたはバージョン不一致時に go install）
ensure-wails:
	@if ! command -v wails >/dev/null 2>&1; then \
		go install github.com/wailsapp/wails/v2/cmd/wails@$(WAILS_VERSION); \
	elif ! wails version 2>/dev/null | grep -Fq "$(WAILS_VERSION)"; then \
		go install github.com/wailsapp/wails/v2/cmd/wails@$(WAILS_VERSION); \
	fi

## ネイティブプラットフォームのみビルド
build-native: ensure-wails
	wails build

## Windows 版のみビルド（linux/WSL からは mingw-w64 が必要）
build-windows: ensure-wails
	wails build -platform windows/amd64

## Windows 頒布 zip（CI と同じレイアウト: exe + LICENSE + README.txt + checksums.txt）
package-windows: build-windows
	mkdir -p $(RELEASE_DIST)
	go run ./cmd/package-windows --root $(CURDIR) --exe build/bin/vrchat-tweaker.exe --out $(RELEASE_DIST)

release-zip: package-windows

## フロントエンドのみビルド
build-front:
	cd frontend && pnpm run build

## バックエンド（Go）のみビルド
build-back:
	go build ./...

## Wails 開発サーバ（DISPLAY 無し環境向け: DevContainer 等では xvfb で仮想 X を用意）
## ブラウザは VSCode のポート転送で http://localhost:34115 を開く
dev-wails: ensure-wails
	xvfb-run -a wails dev

# --- Lint ---

## 全体の Lint（Go + Frontend）
lint: lint-back lint-front

## バックエンド Lint（golangci-lint）
## キャッシュをリポジトリ配下に置き、~/.cache が書けない環境での警告スパムを避ける
lint-back:
	GOLANGCI_LINT_CACHE=$(CURDIR)/.cache/golangci-lint golangci-lint run ./...

## フロントエンド Lint（ESLint + tsrs + vue-tsc）
lint-front:
	cd frontend && pnpm run lint
	cd frontend && pnpm run typecheck

# --- セキュリティ監査 ---

## 全体の脆弱性監査（govulncheck + pnpm audit）
audit: audit-back audit-front

## バックエンド脆弱性監査（govulncheck）
## `go run pkg@version` は go.mod を無視して新しい Go toolchain へ切り替わるため、go.mod の go バージョンへ固定する
audit-back:
	@test -n "$(GO_MOD_VERSION)" || { echo "error: go directive not found in go.mod" >&2; exit 1; }
	GOTOOLCHAIN=go$(GO_MOD_VERSION) go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

## フロントエンド脆弱性監査（pnpm audit）
audit-front:
	cd frontend && pnpm audit --audit-level=moderate

# --- フォーマット ---

## 全体のフォーマット（Go + Frontend）
fmt: fmt-back fmt-front

## バックエンドフォーマット（go fmt）
fmt-back:
	go fmt ./...

## フロントエンドフォーマット（Prettier）
fmt-front:
	cd frontend && pnpm run format

# --- テスト ---

## 全体のユニットテスト（Go + Frontend）
test: test-back test-front

## バックエンドテスト（go test）
test-back:
	go test -v -race -cover ./cmd/... ./internal/...

## フロントエンドテスト（Vitest）
test-front:
	cd frontend && pnpm run test

# --- E2E テスト ---

## E2E テスト環境の初回セットアップ（pnpm install + Playwright chromium）
setup-e2e: install-front test-e2e-install

## E2Eテスト（Playwright）
## 初回は `make setup-e2e`（または `make test-e2e-install`）でブラウザをインストール
## 手元で通常の `pnpm run dev` が :5173 を占有していると E2E 用サーバーが起動できないため、失敗時は dev を止めてから再実行すること
test-e2e:
	cd frontend && pnpm run test:e2e

## Playwright ブラウザ（chromium）のインストール
test-e2e-install:
	cd frontend && pnpm exec playwright install --with-deps chromium

# --- ユーティリティ ---

## Git hooks（Lefthook）のインストール — clone 後に一度実行
setup-hooks:
	@command -v lefthook >/dev/null 2>&1 || go install github.com/evilmartians/lefthook/v2/cmd/lefthook@$(LEFTHOOK_VERSION)
	@PATH="$$(go env GOPATH)/bin:$$PATH" lefthook install

## WSL: Windows 側の DB・VRChat ログを var/ に symlink（var/local.env が必要）
link-var:
	bash scripts/link-windows-var.sh

## フロントエンド依存関係のインストール
install-front:
	cd frontend && pnpm install --frozen-lockfile

## クリーン（ビルド成果物の削除）
clean:
	rm -rf frontend/dist build/bin $(RELEASE_DIST)
	go clean -cache

## ヘルプ
help:
	@echo "vrchat-tweaker Makefile"
	@echo ""
	@echo "ビルド:"
	@echo "  make build         - フルビルド（native + Windows）"
	@echo "  make build-native  - ネイティブプラットフォームのみビルド"
	@echo "  make build-windows - Windows 版のみビルド"
	@echo "  make package-windows - Windows zip を dist/ に生成（build-windows 含む）"
	@echo "  make release-zip   - package-windows のエイリアス"
	@echo "  make build-front   - フロントエンドのみビルド"
	@echo "  make build-back    - バックエンド（Go）のみビルド"
	@echo "  make dev-wails     - Wails dev（xvfb 付き・ヘッドレス向け）"
	@echo ""
	@echo "品質チェック:"
	@echo "  make lint         - 全体の Lint（golangci-lint + ESLint + tsrs + vue-tsc）"
	@echo "  make lint-back    - バックエンド Lint"
	@echo "  make lint-front   - フロントエンド Lint"
	@echo "  make audit        - 依存・stdlib の脆弱性監査（govulncheck + pnpm audit）"
	@echo "  make audit-back   - バックエンド脆弱性監査（govulncheck）"
	@echo "  make audit-front  - フロントエンド脆弱性監査（pnpm audit）"
	@echo ""
	@echo "フォーマット:"
	@echo "  make fmt          - 全体のフォーマット（go fmt + Prettier）"
	@echo "  make fmt-back     - バックエンドフォーマット"
	@echo "  make fmt-front    - フロントエンドフォーマット"
	@echo ""
	@echo "テスト:"
	@echo "  make test         - 全体のユニットテスト"
	@echo "  make test-back    - バックエンドテスト"
	@echo "  make test-front   - フロントエンドテスト"
	@echo "  make setup-e2e    - E2E 環境の初回セットアップ"
	@echo "  make test-e2e     - E2Eテスト（Playwright）"
	@echo "  make test-e2e-install - Playwright ブラウザのインストール"
	@echo ""
	@echo "その他:"
	@echo "  make setup-hooks   - Git pre-commit hooks（Lefthook）を有効化"
	@echo "  make link-var      - WSL: Windows の DB/ログを var/ に symlink"
	@echo "  make install-front - フロントエンド依存関係のインストール"
	@echo "  make clean        - ビルド成果物の削除"
	@echo "  make help         - このヘルプを表示"
