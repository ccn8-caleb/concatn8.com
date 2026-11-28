---
# DRAFT translation: review before publishing.
status: 開発中
summary: 混在したインフラスタックを一つのコントロールタワーにまとめる、Go 製のオペレーターポータル兼プラットフォームの設計図です。
repo_note: リポジトリは近日公開予定です。
why: |
  前職で「あったらよかった」と思っていたアプリです。混在したインフラスタックを
  一か所に集約し、そこから意味のあるデータを引き出し、作業が必要なときには詳細な
  ツールへすぐに移れる、明快なコントロールタワーです。
stack: [Go, Astro, PostgreSQL, Docker, OpenBao, Prometheus, Grafana, Playwright, GitHub Actions, Terraform（予定）, Flux（予定）]
roadmap:
  - title: VSCode ブリッジを通じて、テンプレートビルダーからリポジトリへ直接書き込む
    status: now
  - title: リポジトリを公開する
    when: 2026年12月
    status: next
  - title: Terraform によるクラウド基盤（アカウントと IAM、ネットワーク、マネージド Kubernetes、データベース）
    status: next
  - title: Flux による GitOps でのクラスター状態管理
    status: later
  - title: FinOps（PR ごとのコスト見積もり、時間外のスケールダウンなど）
    status: later
  - title: これまでのセルフホスティングの経験から発展させたリファレンススタック（SSO、Git ホスティング、チャット、ファイルストレージ、モニタリング）
    status: later
---

名前の由来は、割れた陶器を金の漆で修復する日本の伝統技法「金継ぎ」です。継がれた
器は元と同じか、それ以上に丈夫になります。プロジェクトのモットーは
*「過去の失敗から学ぶ。粘り強く、大胆に、美しく、そして揺るぎなく再建する。」*です。

## 現在できること

| 構成要素 | 内容 |
|---|---|
| **オペレーターポータル** | Astro 製の UI を組み込んだ Go の API を、単一のバイナリで提供します。パスワードと認証アプリ、または Authentik や Microsoft 365 経由の SSO でサインインできます。アカウントは招待制で、閲覧者・オペレーター・管理者のロールと監査ログを備えています。 |
| **ポリシースキャン** | `kintsugi-audit` は、Kubernetes のラベル、Terraform のタグ、Docker のラベルをリポジトリのポリシーと照合する CLI です。ローカルでも CI でも実行でき、違反があれば失敗します。 |
| **インフラのライブビュー** | 稼働中のコンテナを CPU・メモリ・ヘルス状態とともに表示します。推定ホスティングコストを含め、実際のメトリクスに基づくサマリーカードもあります。 |
| **テンプレートビルダー** | Terraform、Kubernetes、GitHub Actions の構成要素をドラッグ＆ドロップで組み立てます。オペレーターが下書きし、管理者が公開します。ライブプレビューとポリシーチェック付きです。 |
| **モニタリングとシークレット** | Docker ホスト向けにプロビジョニング済みの Grafana・Prometheus ダッシュボードと、開発用の OpenBao シークレットストア（本番では AWS SSM）を備えています。 |

変更のたびに、CI で Go のテストと Playwright のブラウザテストを実行しています。

## 今後の方向性

Kintsugi はプラットフォームを 4 つのレイヤーに分けています。Terraform による
**クラウド基盤**、スタック全体の**設定とシークレット**、**GitOps** によるリリース
管理、そして**オブザーバビリティと FinOps** です。`Development` は速く安く保ち、
`Staging` と `Production` には厳格な分離、専用のデータ層、自動ロールバックを
用意します。
