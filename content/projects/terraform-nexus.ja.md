---
# DRAFT translation: review before publishing.
status: 拡充中
summary: 仕事や個人プロジェクトで構築してきたインフラをもとにした、AWS・Azure・GCP 向けの Terraform テンプレート集です。
why: |
  これまで手がけてきた、または現在手がけている仕事をもとにした、Terraform で
  構築を始めるための出発点です。
roadmap:
  - title: Kintsugi のクラウド基盤から生まれたモジュールを追加する
    status: next
---

リポジトリはプロバイダーごとに整理されています（`terraform-aws`、`terraform-az`、
`terraform-gcp`）。Kintsugi の Terraform レイヤーが形になるにつれて、再利用できる
モジュールを単体のテンプレートとしてここに追加していきます。
