---
# The body is a DRAFT translation: review before publishing.
summary: "CI/CD のヘルパーをまとめた Go 製の単一バイナリ `bh`。Terraform の plan チェック、レジストリへのログインとイメージのプッシュ、GitLab CI や GitHub Actions からの Amazon ECS・Azure Container Apps・Kubernetes へのコンテナリリースを扱います。"
why: |
  パイプラインには、どのプロジェクトにもコピーされ、誰もテストしない壊れやすい
  シェルスクリプトが溜まりがちです。前職でのビルドツールの仕事が、今回の `bh` の
  土台になっています。その仕事を見直し、Go で作り直してオープンに公開しました。
  テストされたコード、わかりやすい出力、一貫した終了コードを備え、チームが使う
  CI システムを選びません。
roadmap:
  - title: Amazon ECS と Azure Container Apps への bh release
    when: 0.1.4–0.1.5
    status: done
  - title: AKS・EKS・任意の kubeconfig コンテキストへの Kubernetes デプロイ
    when: 0.1.6
    status: done
  - title: Terraform による検証用環境と、実クラウドに対するエンドツーエンドテスト
    when: 0.1.7
    status: done
    detail: |
      すべてのリリース先を備えた短期間だけの AWS・Azure 環境をテストが構築・削除し、
      認証情報は実行ごとに OIDC または OpenBao から発行します。
  - title: すべてのリリース先が実クラウドでのテストに合格し、Container Apps の失敗も原因を表示
    when: 0.1.8
    status: done
    detail: |
      最初の Azure での実行で、Container Apps の失敗の報告に関するバグが 3 つ
      見つかりました。修正し、リリース前に Azure で動作を確認しています。
  - title: すべてのコマンドを偽のクラウド CLI に対してエンドツーエンドでテストし、CI でカバレッジ 85% 以上を必須に
    when: 0.1.10
    status: done
  - title: Container Apps で壊れたイメージを 10 分ではなく 1 分以内に検出
    when: 0.1.17
    status: done
    detail: bh がレプリカの状態を読むようになり、存在しないイメージやクラッシュするコンテナーはデプロイから約 1 分で失敗します。Azure で確認済みです。
  - title: "`bh run -- <command>`: どのツールのコマンドもそのまま実行し、時間を計り、複数のディレクトリで繰り返し、JSON でレポート"
    when: 0.1.18
    status: done
    detail: フラグはツールのものをそのまま使うので、新しく覚えることはありません。bh はコマンドの周りに必要なものだけを足します。
  - title: ステップやジョブの間で共有するレポートと、GitHub のジョブサマリー向けの表へのまとめ
    when: 0.1.19
    status: done
  - title: "0.2.0: CI のすべてのステップを bh で包んで記録・検証し、カスタムリソースも CRD に照らして検証"
    when: 0.2.0
    status: done
    detail: bh はデプロイ用ヘルパーの集まりから、CI のすべてのステップを通すラッパーになりました。Kintsugi のパイプライン画面と infra-nexus の CI がそのレポートを読み込みます。
  - title: すぐに使えるパイプラインテンプレート（GitHub の composite action と GitLab CI コンポーネント）
    status: later
---

`bh` は、ヘルパーを対象のツールごとにまとめています。`--help` の書き方、シェル補完、終了
コード（`0` は合格、`1` は問題あり、`2` は使い方の誤り）は、すべてのコマンドで共通です。
コードから生成したコマンドリファレンスを含むドキュメントは、
[build-docs.concatn8.com](https://build-docs.concatn8.com)（英語）にあります。

| グループ | 用途 |
| --- | --- |
| `bh run` / `bh report` | 任意のコマンドをそのまま実行し、時間を計って JSON レポートに記録。ジョブの各ステップを表にまとめる |
| `bh terraform` | フォーマットと検証のチェック、プルリクエスト向けの plan の要約、リソースの削除を防ぐゲート |
| `bh github` | ステップの出力、ジョブサマリー、同じコメントを更新し続けるプルリクエストコメント |
| `bh kubernetes` | デプロイとスケーリング、ロールアウトの並列待機、AKS と EKS の認証情報、`:latest` やバージョン未固定のイメージの検出、マニフェストとカスタムリソースの検証 |
| `bh docker` | AWS、Azure、Google Cloud などのレジストリへのログイン、全ジョブで一致するタグ付け、プッシュ |
| `bh ecs` / `bh aca` | ECS サービスや Container App へのイメージのデプロイ、完了の待機、失敗した理由の表示 |
| `bh release` | パイプライン変数で一度設定すれば済む、コンテナリリース全体（プッシュ、デプロイ、後片付け） |
| `bh static` | 静的な PWA 向けの、バージョン付きアセット URL と Service Worker の事前キャッシュ |

**どのパイプラインでも同じリリース。** `bh release` には、前職でリリースツールをつくって
学んだことを、Go で見直して取り入れています。インターフェースはパイプライン変数です。
レジストリ、イメージ、サービスを設定すれば、クラウドとデプロイ先は `bh` が判断します。
ブランチ、コミット、パイプライン番号は、GitLab CI からも GitHub Actions からも同じように
読み取ります。カナリアモードでは、まず本番前の環境にデプロイし、リリースが失敗すれば
その環境を縮小して元に戻します。

**理由がわかる失敗。** デプロイが、ただタイムアウトして終わることはありません。ECS の
タスクが停止すれば、`bh ecs deploy` がその理由を表示します。Container App が起動できな
ければ、`bh aca` は約 1 分で失敗し、システムログを表示します。Pod がイメージを取得でき
ないときやクラッシュを繰り返すときは、`bh kubernetes deploy` がすぐに失敗し、コンテナの
最後のログを表示します。

**実際のクラウドでテスト。** エンドツーエンドテストは、Terraform で短期間だけの環境を
構築し、5 つのリリースシナリオ（正常なカナリア、正常なデプロイ、存在しないイメージ、
クラッシュするコンテナ、後片付け）を実行して、最後に必ずすべてを削除します。`bh release`
は Amazon ECS、Amazon EKS、Azure Kubernetes Service、Azure Container Apps のすべてで
合格しています。最初の Azure での実行では実際のバグが見つかり、修正して Azure で確認して
からリリースしました。

**小さく刻むリリース。** 機能はそれぞれ個別のパッチリリースとして、変更履歴とともに公開
します（記載がなければテストが失敗し、ビルドが通りません）。設計上の決定は、コードと同じ
リポジトリに記録しています。
