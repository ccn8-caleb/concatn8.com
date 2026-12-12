---
# DRAFT translation: review before publishing.
status: 拡充中
summary: CI でテストしているリファレンスインフラです。AWS 向けの Terraform モジュール、それを組み合わせた AWS・Azure の環境、そしてそのクラスター上で動く Kubernetes のレイヤーをまとめています。
why: |
  ネットワークからクラスター、ワークロードまでの流れを、すべてテストされた状態で
  一か所でたどれるように公開したリポジトリです。以前の Terraform と CloudFormation
  のテンプレート集を置き換えました。ここにあるのはインフラだけです。デプロイや
  リリースの仕組みは build-helpers にあり、そのエンドツーエンドテストがこの環境を
  実際のクラウドに適用しています。
roadmap:
  - title: AWS のネットワーク、ECS Fargate、EKS、GitHub OIDC ロールのモジュール
    when: 0.1.0
    status: done
  - title: build-helpers のエンドツーエンドテストで使う AWS・Azure の環境
    when: 0.1.0
    status: done
    detail: ECS、EKS、Container Apps、AKS に加えて、一度だけ作成する GitHub OIDC の ID も含みます。そのため CI はクラウドの鍵を持ちません。
  - title: バージョン付きリリースと、すべての Terraform ディレクトリでのテストの必須化
    when: 0.1.0
    status: done
  - title: kind・EKS・AKS 向けの Kustomize オーバーレイ
    when: 0.1.1
    status: done
    detail: EKS と AKS では、レプリカ 3 つをアベイラビリティーゾーンに分散させます。
  - title: Flux による GitOps（各クラスターが自分のオーバーレイを同期）
    when: 0.1.2
    status: done
    detail: EKS と AKS は認証情報なしでリリースタグに追従します。CI では、kind がテスト中のコミットに追従します。
  - title: build-helpers を通した CI のステップごとのレポート（所要時間と、ジョブごとのまとめ）
    status: now
  - title: 各クラスターが選んで使うモジュールとしてのプラットフォーム（Envoy Gateway による Gateway API、cert-manager、workload identity を使う external-secrets、OpenBao、Prometheus と Grafana）
    status: now
    detail: モジュールはそれぞれ専用の Flux Kustomization で、依存するモジュールの準備ができてから適用されます。失敗しても止まるのはそれに依存するものだけです。CI では kind 上でモジュールごとに単体でテストしています。
  - title: Flux が適用したリリースを、コミットステータスとして GitHub に報告
    status: later
  - title: アドミッションポリシー
    status: later
---

- **モジュール:** AWS 向けの再利用できる Terraform です。NAT ゲートウェイなしで
  パブリックサブネットだけを持つ VPC、デプロイツールがサービスを更新する ECS Fargate
  クラスター、アクセスエントリ付きの EKS クラスター、鍵を保存せずに GitHub Actions が
  引き受ける IAM ロールがあります。各モジュールの README のリファレンスはコードから
  生成しているので、両者がずれることはありません。
- **環境:** モジュールを組み合わせた、そのまま適用できるルート構成です。最初の環境は、
  [build-helpers](/projects/build-helpers/) のエンドツーエンドテストのデプロイ先と
  なる AWS・Azure のターゲット（ECS、EKS、Container Apps、AKS）です。
- **Kubernetes:** restricted Pod Security 標準に沿ったリファレンスのワークロードです。
  非 root ユーザーが読み取り専用のファイルシステムで動かし、イメージはダイジェストで
  固定しています。プローブ、PodDisruptionBudget、ダウンタイムなしのロールアウトも
  備えています。クラスター（kind・EKS・AKS）ごとにオーバーレイがあり、Flux が最新の
  リリースと同期させます。CI はプッシュのたびにすべてのオーバーレイを使い捨ての kind
  クラスターへ適用して Service 経由でスモークテストし、さらに Flux でコミットから
  ロールアウトしてもう一度テストします。

**テスト:** モックプロバイダーを使った plan のみの `terraform test` を 28 件実行し、
8 つの Terraform ディレクトリすべてをカバーしています。入力値の検証ルールにも、それぞれ
発動させるテストがあります。テストが欠けたディレクトリやルールがあれば CI が失敗
します。リリースにはタグを付け（`?ref=v0.1.2`）、バージョンごとに変更履歴を書いています。
