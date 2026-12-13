# Homelab Terraform Provider Metadata 基本設計書

# 4. Management API連携設計

## 4.1 APIマッピング

| Terraform操作 | Method | APIパス |
|---|---|---|
| Instance Create | PUT | /api/v1/instances/{id} |
| Instance Read | GET | /api/v1/instances/{id} |
| Instance Update | PUT | /api/v1/instances/{id} |
| Instance Delete | DELETE | /api/v1/instances/{id} |
| SSH Key Create | POST | /api/v1/ssh-keys |
| SSH Key Read | GET | /api/v1/ssh-keys/{id} |
| SSH Key Delete | DELETE | /api/v1/ssh-keys/{id} |
| Hypervisor Read | GET | /api/v1/hypervisors/{id} |
| Network Read | GET | /api/v1/networks/{id} |
| IP Addresses Read | GET | /api/v1/networks/{id}/ip-addresses |

名前による検索を指定した場合は、各一覧APIを取得して完全一致する対象を検索する。

一致する対象が0件または複数件の場合はエラーとする。

# 5. Provider設定

## 5.1 Provider情報

| 項目 | 値 |
|---|---|
| Provider Type Name | metadata |
| バイナリ名 | terraform-provider-metadata |
| 開発用Source Address | homelab.internal/takkiiiiiiiii/metadata |
| GitHub Repository | homelab-terraform-provider-metadata |

Source Addressは暫定案とし、正式配布前に確定する。

## 5.2 設定項目

| 属性 | 型 | 必須 | 説明 |
|---|---|---|---|
| endpoint | String | Yes | Management APIのBase URL |
| seed_endpoint | String | Yes | ゲストVMからアクセス可能なBase URL |
| token | String | Yes | Management API Token |
| timeout | Integer | No | HTTPリクエストのタイムアウト秒数 |

tokenはSensitive属性とする。

## 5.3 環境変数

| 環境変数 | 対応属性 |
|---|---|
| METADATA_API_ENDPOINT | endpoint |
| METADATA_SEED_ENDPOINT | seed_endpoint |
| METADATA_API_TOKEN | token |
| METADATA_API_TIMEOUT | timeout |

明示的なProvider設定を環境変数より優先する。

timeoutのデフォルトは30秒とする。

## 5.4 設定例

```hcl
terraform {
  required_providers {
    metadata = {
      source = "homelab.internal/takkiiiiiiiii/metadata"
    }
  }
}

provider "metadata" {
  endpoint      = "http://127.0.0.1:18080"
  seed_endpoint = "http://192.168.100.15:8080"
  timeout       = 30
}
```

Management API Tokenは環境変数から取得する。

# 6. Resource基本設計

## 6.1 metadata_instance

VMのメタデータを管理するResource。

### 基本属性

| 属性 | 型 | 設定 |
|---|---|---|
| id | String | Required・RequiresReplace |
| hostname | String | Required |
| hypervisor_id | String | Required |
| role | String | Required |
| environment | String | Required |
| description | String | Optional |
| network_interfaces | List(Object) | Required |
| ssh_key_ids | Set(String) | Required |
| cloud_config | Object | Required |
| metadata_token | String | Required・Sensitive |
| seed_url | String | Computed・Sensitive |
| smbios_serial | String | Computed・Sensitive |

APIの整数IDは最大uint64まで対応するため、Terraform上では10進数文字列として扱う。

HTTPクライアント内でuint64に変換し、APIにはJSONの整数として送信する。float64を経由しない。

### network_interfaces

| 属性 | 型 | 制約 |
|---|---|---|
| name | String | 1〜32文字 |
| network_id | String | 正の整数文字列 |
| mac_address | String | MACアドレス |
| ip_addresses | Set(String) | IPv4・1件以上 |

network_interfacesは必ず1件とする。

MACアドレスはAPIの応答形式に合わせ、小文字のコロン区切りを使用する。

複数のIPv4アドレスを同一NICに登録できる。

### cloud_config

| 属性 | 型 | デフォルト |
|---|---|---|
| username | String | 必須指定 |
| timezone | String | Asia/Tokyo |
| ssh_pwauth | Boolean | false |
| disable_root | Boolean | true |
| sudo_nopasswd | Boolean | false |
| package_update | Boolean | false |
| packages | List(String) | [] |
| vendor_data | String・Sensitive | null |

デフォルト値はHomelab向けのProvider設計値であり、APIの既定値ではない。

PUT時はAPIが要求する必須項目をすべて送信する。

packagesが空の場合もAPIには空配列を送信する。cloud-init YAMLでの省略処理はMetadata APIが担当する。

sudo_nopasswd=falseの場合、現行APIではOSパスワードを設定できないため、通常はsudoを利用できない点をドキュメントに明記する。

### 入力例

```hcl
resource "metadata_instance" "dns01" {
  id            = random_uuid.dns01.result
  hostname      = "dns01"
  hypervisor_id = data.metadata_hypervisor.vm_host.id

  role        = "dns"
  environment = "home"
  description = "Primary DNS Server"

  metadata_token = random_id.dns01_token.hex

  network_interfaces = [{
    name        = "nic0"
    network_id  = data.metadata_network.home_lan.id
    mac_address = "52:54:00:00:02:01"

    ip_addresses = [
      "192.168.100.11"
    ]
  }]

  ssh_key_ids = [
    data.metadata_ssh_key.operator.id
  ]

  cloud_config = {
    username        = "yudai"
    timezone        = "Asia/Tokyo"
    ssh_pwauth      = false
    disable_root    = true
    sudo_nopasswd   = true
    package_update  = true
    packages        = ["bind9"]
  }
}
```

## 6.2 metadata_ssh_key

| 属性 | 型 | 設定 |
|---|---|---|
| id | String | Computed |
| name | String | Required・RequiresReplace |
| public_key | String | Required・RequiresReplace |

公開鍵のみを受け付ける。

秘密鍵やauthorized_keysの鍵オプションは受け付けない。

他のインスタンスから参照されているSSH Keyの削除が409となった場合は、Stateを保持してエラーを返す。

既存VMの鍵変更は、別のSSH Keyを作成し、関連付けを変更してから旧Keyを削除する運用とする。

# 7. Data Source基本設計

## 7.1 metadata_hypervisor

検索条件：

- id
- name

いずれか一方を指定する。

取得属性：

- id
- name
- management_ip
- description

## 7.2 metadata_network

検索条件：

- id
- name

いずれか一方を指定する。

取得属性：

- id
- name
- cidr
- gateway
- nameservers
- dhcp_start
- dhcp_end
- description

## 7.3 metadata_ssh_key

検索条件：

- id
- name

いずれか一方を指定する。

取得属性：

- id
- name
- public_key

## 7.4 metadata_ip_addresses

検索条件：

- network_id

取得属性：

- addresses
  - id
  - network_id
  - interface_id
  - ip_address
  - description

interface_idがnullの場合は予約済みIPとして扱う。

一覧に存在しないIPが必ず利用可能であるとは判断しない。DHCP範囲やAPI側の予約ポリシーも存在するため、最終的な割り当て可否はPUTの結果で判断する。

# 8. リソースライフサイクル設計

## 8.1 Create

1. Terraform Planから入力値を取得する。
2. 入力値のバリデーションを実施する。
3. UUIDとmetadata_tokenを取得する。
4. GETで対象UUIDの存在を確認する。
5. 未登録の場合はPUTでインスタンスを作成する。
6. APIのレスポンスを取得する。
7. seed_urlとsmbios_serialを生成する。
8. Terraform Stateへ保存する。

既存UUIDが存在する場合は無条件に上書きしない。

以前のCreate失敗からの再実行では、保存済みのメタデータとSeed認証を確認し、同一リクエストであることを確認できる場合のみ復旧を許可する。

内容が一致しない場合はエラーとして運用者による確認を要求する。

現行APIには条件付き作成や所有権判定機能がないため、UUIDの共有や他のStateによる二重管理は禁止する。

## 8.2 Read

1. StateからUUIDを取得する。
2. GETで現在の情報を取得する。
3. APIの応答をStateへ反映する。
4. metadata_tokenは既存Stateから維持する。
5. Seed URL関連属性を維持または再計算する。

管理APIのGETではトークンを取得できない。

404の場合はリソースが削除されたと判断し、Stateから除去する。

401、500、503、タイムアウトの場合はStateを削除せず、エラーを返す。

## 8.3 Update

1. Planから更新後の属性を取得する。
2. Stateから既存リソースの識別情報を取得する。
3. 更新後の全属性を使用してPUTする。
4. APIの応答をStateへ反映する。
5. Seed URL関連属性を更新する。

部分更新は行わない。

通常の更新ではUUIDとmetadata_tokenを変更しない。

metadata_tokenを明示的に変更した場合は、libvirt側のSeed URLも変更する必要がある。

## 8.4 Delete

1. StateからUUIDを取得する。
2. DELETEを実行する。
3. 204または対象不存在が確定した404で成功とする。
4. Stateから削除する。

API障害や参照制約エラーが発生した場合は、Stateを保持する。

VMの削除が先、メタデータの削除が後になるよう、homelab-infraで依存関係を定義する。

## 8.5 Import

SSH Key Resourceは数値IDによるImportを実装する。

metadata_instanceはGETでトークンを復元できないため、初期リリースではImport非対応とする。

将来的には既存トークンを安全に引き継ぐ方法、Seed認証の確認、トークン再発行を含めて設計する。

トークンをImport IDやコマンドライン引数に含めない。

# 9. UUID・トークン管理

## 9.1 UUID

UUIDはVMメタデータを一意に識別する。

MVPではhashicorp/random Providerを利用し、UUIDを生成・永続化する。

```hcl
resource "random_uuid" "dns01" {}
```

terraform applyのたびにUUIDを生成し直してはならない。

## 9.2 Metadata Token

暗号学的乱数32バイトを使用し、64文字のhex形式で生成する。

```hcl
resource "random_id" "dns01_token" {
  byte_length = 32
}
```

Metadata TokenはTerraform Stateで永続管理する。

通常のplan、apply、refresh、Updateで自動的に再生成してはならない。

## 9.3 Seed URL

次の形式で生成する。

```text
{seed_endpoint}/nocloud/{id}/{metadata_token}/
```

末尾のスラッシュを必須とする。

## 9.4 SMBIOS Serial

次の形式で生成する。

```text
ds=nocloud;s={seed_url}
```

例：

```text
ds=nocloud;s=http://192.168.100.15:8080/nocloud/<UUID>/<TOKEN>/
```

# 10. HTTPクライアント設計

## 10.1 共通仕様

- Management APIにはAuthorization: Bearerヘッダーを付与する。
- JSONリクエストにはContent-Type: application/jsonを設定する。
- HTTPクライアントを再利用する。
- context.Contextによるキャンセルに対応する。
- レスポンスBodyを必ずCloseする。
- 最大レスポンスサイズを制限する。
- 別ホストへのリダイレクトを自動追従しない。
- APIエラーを構造化して処理する。

## 10.2 HTTPステータス

| Status | 処理 |
|---|---|
| 200 | 取得・更新成功 |
| 201 | 作成成功 |
| 204 | 削除成功 |
| 400 | 入力値・リクエスト形式エラー |
| 401 | 認証エラー |
| 404 | 対象不存在。操作ごとに処理を分ける |
| 409 | IP・MAC・参照制約などの競合 |
| 413 | リクエストサイズ超過 |
| 415 | Content-Typeエラー |
| 422 | ネットワーク設定不整合 |
| 500 | サーバー内部エラー |
| 503 | DB利用不可・一時障害など |

APIのerror.codeおよび安全なエラーメッセージをTerraform Diagnosticに変換する。

PUT時の404をリソース削除として扱わない。

## 10.3 リトライ

GET、同一本文・UUID・トークンによるPUT、DELETEは、一時的な通信障害や503に対して限定的に再試行できる。

最大3回の試行とし、指数バックオフを使用する。

400、401、409、422などは自動再試行しない。

POSTによるSSH Key登録は冪等性が保証されていないため、自動再試行しない。

Createの通信結果が不明な場合は、APIの一覧・GETを利用して登録状況を確認する。

# 11. ネットワーク・認証設計

## 11.1 Management API

現在のMetadata APIはmetadata01の127.0.0.1:8080にバインドされている。

Provider開発時はSSHポートフォワーディングを使用する。

```bash
ssh -N \
  -o ExitOnForwardFailure=yes \
  -L 127.0.0.1:18080:127.0.0.1:8080 \
  yudai@192.168.100.15
```

Providerは127.0.0.1:18080へ接続する。

## 11.2 NoCloud Endpoint

VMは以下のLAN向けエンドポイントからSeedを取得する。

```text
http://192.168.100.15:8080/nocloud/
```

Management APIのendpointをSeed URLの生成に使用してはならない。

## 11.3 セキュリティ要件

- Management Tokenをソースコードに記載しない。
- Management Tokenを環境変数から受け取る。
- Metadata Token、Seed URL、SMBIOS SerialをSensitiveにする。
- HTTPリクエストBodyや認証ヘッダーをログ出力しない。
- トークンを含むURLをログ出力しない。
- Terraform State、PlanをGitにコミットしない。
- CIログへの秘密情報の露出を防止する。
- Stateの暗号化、アクセス制御、ロック、バックアップを行う。

Sensitive属性はStateを暗号化する機能ではない。

現行NoCloudのHTTP通信は平文であるため、信頼済みLAN内に限定する。HTTPS化は別フェーズとする。

# 12. libvirt Provider連携

## 12.1 責務分離

Metadata Providerは以下を担当する。

- メタデータ登録
- UUID・トークンの受け取りと保持
- Seed URL生成
- SMBIOS Serial生成

libvirt Providerは以下を担当する。

- 仮想ディスク作成
- VM作成
- NIC・MAC設定
- SMBIOS設定
- VMライフサイクル管理

## 12.2 依存関係

libvirt Domainから以下の属性を参照する。

- metadata_instance.id
- metadata_instance.smbios_serial
- metadata_instance.network_interfaces

これにより、メタデータ登録完了後にVMを作成する。

削除時は依存関係の逆順でVMを削除してからメタデータを削除する。

libvirt Providerのバージョンを固定し、SMBIOS設定を実際に生成したDomain XMLで検証する。

## 12.3 構築済みVMの設定変更

Metadata APIへのPUTが成功しても、構築済みVMのOS設定が即時変更されるわけではない。

manual_cache_clean: trueによって既存のcloud-initキャッシュが信頼されるため、固定IP・SSH Key・パッケージなどの変更は、別途構成管理またはVM再構築で反映する。

実行中のVMからIPのDB割り当てを解除する操作などは、homelab-infra側で適切な停止・移行手順を設ける。

# 13. ディレクトリ構成

```text
homelab-terraform-provider-metadata/
├── .github/
│   └── workflows/
│       └── ci.yml
├── internal/
│   ├── client/
│   │   ├── client.go
│   │   ├── errors.go
│   │   ├── models.go
│   │   ├── instances.go
│   │   ├── ssh_keys.go
│   │   ├── hypervisors.go
│   │   ├── networks.go
│   │   └── client_test.go
│   └── provider/
│       ├── provider.go
│       ├── instance_resource.go
│       ├── instance_resource_test.go
│       ├── ssh_key_resource.go
│       ├── hypervisor_data_source.go
│       ├── network_data_source.go
│       ├── ssh_key_data_source.go
│       ├── ip_addresses_data_source.go
│       └── validators/
├── examples/
│   ├── provider/
│   ├── resources/
│   └── data-sources/
├── docs/
│   ├── requirements.md
│   └── basic-design.md
├── main.go
├── go.mod
├── go.sum
├── Makefile
├── .gitignore
└── README.md
```

## 13.1 レイヤー責務

Provider Layer：

Terraform Schema、Plan、State、Diagnosticを管理する。

Client Layer：

REST APIへの通信、JSON変換、認証、リトライ、エラー処理を管理する。

Terraform固有の型とAPI用のDTOは分離する。

# 14. 非機能要件

| ID | 項目 | 要件 |
|---|---|---|
| NFR-01 | 冪等性 | 同一構成で再applyしても不要な変更が発生しない |
| NFR-02 | 安全性 | 認証情報をログに出力しない |
| NFR-03 | 整合性 | API障害時にStateを不用意に削除しない |
| NFR-04 | 同時実行 | API Clientは並行利用可能とする |
| NFR-05 | 移植性 | macOS ARM64、Linux AMD64・ARM64に対応する |
| NFR-06 | 保守性 | API通信とTerraform処理を分離する |
| NFR-07 | 障害対応 | 一時的なAPI障害から再試行可能とする |
| NFR-08 | 再現性 | 依存ライブラリ・Providerバージョンを固定する |

Metadata API停止時にterraform plan/applyが失敗することは許容する。

既存VMの稼働・再起動はMetadata APIに依存しない。

# 15. テスト設計

## 15.1 Unit Test

- Provider設定の読み込み
- 環境変数と明示設定の優先順位
- UUID・MAC・IPv4バリデーション
- uint64の変換
- URL生成
- JSON変換
- HTTPエラー処理
- リトライ処理
- Sensitive情報のログ抑制
- nullと空配列の取り扱い

## 15.2 Mock API Test

httptestを使用して、各APIの成功・失敗レスポンスを再現する。

特にGETにmetadata_tokenが存在しない場合でも、Stateのトークンが消失しないことを検証する。

## 15.3 Acceptance Test

- metadata_instanceのCreate / Read / Update / Delete
- SSH Keyの登録・参照・削除
- 各Data Sourceの取得
- 同一構成での再apply
- 外部変更の検出
- 404によるリソース削除検出
- 409による競合エラー
- API停止時のState保持
- Create途中の通信切断からの復旧
- PUT再試行時のUUID・トークン維持

テスト専用Metadata APIおよびMySQLを使用し、稼働中の本番DBを利用しない。

## 15.4 実機E2E Test

1. Terraform applyでメタデータとVMを作成する。
2. ISOが接続されていないことを確認する。
3. SSH接続と固定IP設定を確認する。
4. cloud-init statusとスキーマ検証を確認する。
5. 再度terraform planし、差分がないことを確認する。
6. Metadata Server停止中にVMを再起動する。
7. 固定IP・instance-id・SSHホスト鍵の維持を確認する。
8. Metadata Serverを復旧する。
9. terraform destroyでVMとメタデータを削除する。

# 16. CI・配布設計

## 16.1 Pull Request / Push

```bash
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build ./...
```

フォーマット差分のチェックと、テスト専用APIを使用した統合テストを実施する。

## 16.2 ローカル開発

Terraform CLIのdev_overridesを使用して、ローカルビルドしたProviderを実行する。

## 16.3 リリース

初期段階では以下のプラットフォーム向けバイナリを生成する。

- darwin_arm64
- linux_amd64
- linux_arm64

初期配布はローカルインストールまたはfilesystem mirrorを使用する。

GitHub Releasesへの成果物公開と、GitHub Actionsからの安全な取得方法は後続フェーズで実装する。

GitHub Releasesへバイナリを置くだけでは、通常のterraform initによる自動取得はできない点に注意する。

# 17. 完了条件

v0.1.0は以下を満たした時点で完成とする。

- TerraformからMetadata APIのCRUDが可能である。
- Data Sourceから既存インフラ情報を取得できる。
- UUIDとMetadata Tokenが永続化される。
- libvirt ProviderへSeed URLを受け渡せる。
- ISOなしでVMを構築できる。
- 同一構成でterraform planに差分が発生しない。
- terraform destroyで安全に削除できる。
- Metadata Server停止時も構築済みVMが正常に起動する。
- Unit Test・Acceptance Test・CIが成功する。

# 18. 参照資料

- homelab-metadata-api/api/openapi.yaml
- homelab-metadata-api/docs/api-design.md
- homelab-metadata-api/docs/architecture.md
- Terraform Plugin Framework公式ドキュメント
- Terraform Sensitive Data公式ドキュメント
- libvirt Domain XML仕様
