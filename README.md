# Homelab Terraform Provider Metadata

Metadata API v1 を Terraform から管理する Go 製 Provider。開発用 Source Address は `homelab.internal/takkiiiiiiiii/metadata`、対象バージョンは 0.1.0。

## ローカルで使う

Go は go.mod の指定、Terraform CLI は 1.17.3 を使用する。`make build` で bin に実行ファイルを生成する。単体開発には以下を Terraform CLI 設定（~/.terraformrc または TF_CLI_CONFIG_FILE）に記述し、パスをビルド先に合わせる。

```hcl
provider_installation {
  dev_overrides {
    "homelab.internal/takkiiiiiiiii/metadata" = "/absolute/path/to/bin"
  }
  direct {}
}
```

dev_overrides では metadata 単体の構成を直接 plan できる。random や libvirt を含む構成で init する場合は `make dist` で mirror を生成し、次の CLI 設定を使用する。

```hcl
provider_installation {
  filesystem_mirror {
    path    = "/absolute/path/to/bin/mirror"
    include = ["homelab.internal/takkiiiiiiiii/metadata"]
  }
  direct {
    exclude = ["homelab.internal/takkiiiiiiiii/metadata"]
  }
}
```

Management API が localhost 待受の場合は SSH トンネルを開く。

```sh
ssh -N -o ExitOnForwardFailure=yes -L 127.0.0.1:18080:127.0.0.1:8080 yudai@192.168.100.15
```

管理トークンは実行環境の秘密管理から METADATA_API_TOKEN に設定する。endpoint、seed_endpoint、token、timeout を HCL で指定すると、それぞれ METADATA_API_ENDPOINT、METADATA_SEED_ENDPOINT、METADATA_API_TOKEN、METADATA_API_TIMEOUT より優先される。タイムアウトの既定値は30秒。

## 利用例

- [Provider 設定](examples/provider/main.tf)
- [VM メタデータと SSH 公開鍵の登録](examples/resources/main.tf)
- [ハイパーバイザー、ネットワーク、公開鍵、登録済み IP の参照](examples/data-sources/main.tf)
- [libvirt 0.9.9 を使う ISO なしの VM 構成](examples/libvirt/main.tf)

サンプルのホスト名、IP、MAC、エンドポイントを検証環境に合わせて変更する。libvirt 例には対象ホストの bridge と、VM 専用の書き込み可能な cloud-init 対応 qcow2 ディスクを指定する。Domain がメタデータを参照するため、destroy では VM が先に削除される。

UUID と32バイトの Seed トークンを random Provider の State で保持する。同じ UUID を複数の State から管理すると API の PUT が競合する。トークンを変更した場合は SMBIOS Serial も更新する。管理 API は Seed トークンを返さないため、metadata_instance の import は対象外。

SSH Key は `terraform import metadata_ssh_key.operator 123` で取り込める。使用中の鍵を切り替えるときは別名の鍵を作成し、インスタンスの参照先を変更してから旧鍵を削除する。登録済み IP の interface_id が null なら予約済み。一覧に含まれない IP の割り当て可否は PUT 時に API が判定する。

sudo_nopasswd の既定値は false。現行 API では OS パスワードを設定できず、この構成では通常 sudo を利用できない。既存 VM の cloud-init キャッシュは保持されるため、OS 内の変更は構成管理または VM 再構築で反映する。

State と保存した Plan には Seed トークンが含まれる。暗号化、アクセス制御、ロック、バックアップを備えた State 保存先を使用する。Domain XML にもトークンが含まれる。平文 HTTP の Seed Endpoint は信頼済み LAN 内で運用する。

## 検証

`make check` でフォーマット、vet、単体テスト、race、ビルドを実行する。Acceptance Test は CI と同じ使い捨ての Metadata API・MySQL と seed_home_lab.sql を用意して実行する。

```sh
TF_ACC=1 TF_ACC_TERRAFORM_PATH="$(command -v terraform)" go test -count=1 -run TestAccMetadata ./internal/provider
```

専用 API の URL を METADATA_TEST_ENDPOINT、専用の管理トークンを METADATA_TEST_TOKEN に設定する。テストではネットワーク home-lan 上に VM のメタデータと鍵を作成・削除する。CI で非公開の API リポジトリを取得する場合は、読み取り専用の METADATA_API_REPO_READ_TOKEN を Actions Secret に設定する。実機試験の手順と完了条件は[基本設計書](docs/basic-design.md)の第15章、第17章を参照。

## Private GitHub Releases からの配布

正式版は Provider リポジトリの Release に raw binary 3本と `SHA256SUMS` を添付する。v0.1.0 のファイル名は以下のとおり。

| 実行環境 | Release asset |
|---|---|
| macOS ARM64 | `terraform-provider-metadata_v0.1.0_darwin_arm64` |
| Linux AMD64 | `terraform-provider-metadata_v0.1.0_linux_amd64` |
| Linux ARM64 | `terraform-provider-metadata_v0.1.0_linux_arm64` |

### 運用者の公開手順

1. Release Workflow と対象コミットをレビューし、通常の手順で main に取り込む。Makefile の `VERSION` と Provider が報告するバージョンを確認する。
2. Provider リポジトリの Actions Secret `METADATA_API_REPO_READ_TOKEN` に、非公開の `homelab-metadata-api` の Contents 読み取りに限定したトークンを登録する。テストは MySQL サービスコンテナと専用 API を起動し、管理トークンを実行ごとに生成する。
3. 同じタグ・Release・draft が存在しないことを確認する。レビュー済みコミットに運用者が `git tag -a v0.1.0 <reviewed-commit> -m v0.1.0` を実行し、`git push origin refs/tags/v0.1.0` でそのタグだけを送る。
4. Actions の **Release** 実行を確認する。新規タグと Makefile の版が一致すると CI が `make check dist` と Acceptance Test を実行する。成功した実行で生成した3本を検算し、公開ジョブがその artifact を再検算して新規 Release に添付する。公開ジョブだけがこのリポジトリの Contents 書き込みを使用する。
5. 公開ページで4ファイルを確認する。同じ版の Release または draft が残っている場合、再実行は停止する。失敗した実行と draft を調査し、公開済みバイナリの修正は次のバージョンで配布する。

### ダウンロードと検算

Private Release を読めるアカウントで、新しいディレクトリに全ファイルをダウンロードして検算する。

```sh
mkdir metadata-v0.1.0
cd metadata-v0.1.0
gh release download v0.1.0 --repo takkiiiiiiiii/homelab-terraform-provider-metadata \
  --pattern 'terraform-provider-metadata_v0.1.0_*' --pattern 'SHA256SUMS'
shasum -a 256 -c SHA256SUMS
```

Linux では `sha256sum --check SHA256SUMS` も使用できる。Mac と GitHub-hosted Runner で使用する前に、運用者が3行のハッシュをレビューし、別途 homelab-infra の `scripts/metadata-provider.sha256` に固定する。取得側の `scripts/setup-provider.sh release` は実行環境に合う asset を選び、その固定値で検算してから `homelab.internal/takkiiiiiiiii/metadata/0.1.0/<platform>/terraform-provider-metadata_v0.1.0` に実行権限付きで配置する。Runner の取得用トークンには Provider リポジトリの Contents 読み取り権限が必要。
