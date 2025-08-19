# Semantra PoC スケルトン

---

## 🗺️ 1️⃣ 全体構成

```

semantra/
├── app/              # 開発者が触るアプリケーション群
│   ├── api/          # Go (Echo) の API
│   ├── web/          # Next.js の UI
│   ├── worker/       # Redis/ES連携のバッチ(将来)
│   ├── db/           # PostGIS スキーマ & 初期データ
│   ├── gate/         # Kong API Gateway 設定
│   ├── ops/          # docker-compose.dev.yml など
│   ├── Makefile      # 開発者向け操作コマンド
├── env/              # GitOps 用マニフェスト群
│   ├── base/         # kustomization.yaml のベース
│   └── overlays/     # dev / staging / prod 等の差分
├── infra/            # CI/CD & Registry (Forgejo / Harbor)
│   ├── registry/     # Harbor 設定とインストーラ
│   ├── git/          # Forgejo 設定と NGINX Proxy
│   ├── k3d-cluster.yaml # k3d クラスタ設定
│   ├── manifests/    # k8s デプロイ YAML
│   ├── Makefile      # 管理用

```

---

## ⚙️ 2️⃣ 開発環境 (`docker-compose.dev.yml`)

| サービス | 説明                                            |
| -------- | ----------------------------------------------- |
| `db`     | PostgreSQL + PostGIS                            |
| `api`    | Go (Echo) / `air` でホットリロード              |
| `web`    | Next.js (App Router) / `yarn dev`               |
| `worker` | Redis → ES バッチの雛形                         |
| `es`     | Elasticsearch 9.0.x (単一ノード)                |
| `gate`   | Kong Gateway / `kong.yml` に Declarative Config |

すべてボリュームマウントにより、保存すると即反映されます。

---

## ☸️ 3️⃣ k3d + kustomize (GitOps)

| ファイル           | 役割                                                       |
| ------------------ | ---------------------------------------------------------- |
| `k3d-cluster.yaml` | ローカル k3d クラスタ定義 (port mapping, server node 設定) |
| `env/base/`        | `kustomization.yaml` の基本形                              |
| `env/overlays/`    | dev 環境向けのパッチ                                       |
| `infra/manifests/` | 各 Deployment / Service 設定                               |

---

## 🧩 4️⃣ 各 App スケルトン例

### 📘 `api/`

- `GET /healthz` で "ok" を返すだけの Echo ハンドラ
- `internal/` 以下に CQRS / Clean Architecture の雛形あり

### 🎨 `web/`

- `/` にアクセスすると "Semantra UI Skeleton"
- Maplibre / Cesium 連携は拡張予定

### 🛠 `worker/`

- `main()` で "Worker skeleton up" を stdout に出すだけ
- Redis Queue → Elasticsearch Sink を想定

---

## 🔁 5️⃣ 開発フロー

| フェーズ              | 実施方法                     | 説明                              |
| --------------------- | ---------------------------- | --------------------------------- |
| UI / API ローカル開発 | `make dev-up`                | ホットリロード                    |
| DB 設計 & 確認        | `psql` や Adminer            | PostGIS 対応                      |
| バッチテスト          | `log.Println` → stdout       | Redis → ES フローの流れを確認     |
| k3d で本番相当検証    | `make k3d-up && make deploy` | GitOps マニフェスト反映で自動適用 |

---

## 🚢 6️⃣ GitOps チェーン（CI/CD 流れ）

| ステップ          | 誰が   | 説明                                                     |
| ----------------- | ------ | -------------------------------------------------------- |
| ① App Git push    | 開発者 | `api/` `web/` `worker/` を Forgejo に Push               |
| ② Woodpecker CI   | 自動   | テスト・SBOM 生成・Vuln スキャン・Harbor に署名付き Push |
| ③ git-ops-updater | 自動   | `env/` リポの `kustomization.yaml` を自動 PR 作成        |
| ④ PR レビュー     | 開発者 | 差分を確認して `env` main にマージ                       |
| ⑤ Argo CD         | 自動   | Git 差分検知 → k8s に `kubectl apply`                    |
| ⑥ k8s             | 自動   | `Deployment` が Harbor から Pull して起動                |
| ⑦ Argo CD         | 自動   | `Sync` と `Healthy` を監視、差分があれば Self-heal       |

---

## 🛡️ 7️⃣ テスト・セキュリティフロー

| 項目            | 説明                                                                |
| --------------- | ------------------------------------------------------------------- |
| **SBOM Scan**   | `syft` & `grype` で依存と CVE を検証                                |
| **署名**        | `cosign` で Harbor に Push するイメージに署名                       |
| **GitOps PR**   | `infra` `main` は PR 経由でのみ更新、直接 Push しない               |
| **Argo Verify** | 必要に応じて `cosign verify` を Admission Controller に組み込み可能 |

---

## 🚦 8️⃣ 重要な運用原則

| 原則                             | 内容                                |
| -------------------------------- | ----------------------------------- |
| **Git が唯一の Source of Truth** | クラスタの状態を直接操作しない      |
| **CI はデプロイしない**          | CI はイメージを作って PR を作るだけ |
| **人の承認を必ず挟む**           | PR レビューで意図しない変更を防ぐ   |
| **Argo Self-heal**               | 本番の状態がズレたら即差分適用      |

---

## ✅ これで `Semantra PoC` は

- ローカル開発 → GitOps 自動化 → k8s 自動反映 → 改竄防止まで一気通貫
- `k3d` → `EKS` へほぼ無変更で昇格可能
- 誰でもクローンして再現できる OSS 構成

です 🚀
