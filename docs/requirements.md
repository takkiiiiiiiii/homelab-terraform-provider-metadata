# Homelab Terraform Provider Metadata
## 要件定義・基本設計書

- リポジトリ：`homelab-terraform-provider-metadata`
- 対象API：`homelab-metadata-api` v1
- 初期リリース目標：v0.1.0
- 開発言語：Go
- ステータス：設計案

---

# 1. プロジェクト概要

## 1.1 背景

現在、Homelab環境ではKVM/libvirtを利用して仮想マシンを構築している。

Metadata Serverを利用したNoCloudNetによるVM構築は実装済みであり、cloud-init ISOを必要とせず、固定IP、ホスト名、SSH公開鍵などを設定できる。

一方、Metadata APIへのインスタンス登録やSeed URLの生成は手動で実施している。

これらの操作をTerraform Providerとして実装し、VM構築の自動化を実現する。

## 1.2 目的

- Metadata APIの操作をTerraformで宣言的に管理する。
- メタデータ登録とVM構築の依存関係をTerraformで管理する。
- UUIDおよびVM固有トークンを永続的に管理する。
- cloud-init ISOを使用しないVM構築を実現する。
- GitHub ActionsからVMを構築できるようにする。
- 複数の物理ハイパーバイザーに対応する。

## 1.3 関連リポジトリ

| リポジトリ | 責務 |
|---|---|
| homelab-metadata-api | REST API・DB管理・NoCloud配信 |
| homelab-terraform-provider-metadata | Metadata API用Terraform Provider |
| homelab-infra | Terraformによるインフラ構築 |
| ns-conf | DNSゾーン管理 |

# 2. システム構成

Terraform ProviderはManagement APIのクライアントとして動作する。

VMの作成、停止、起動、ディスク管理は既存のlibvirt Providerが担当する。

Metadata Providerから直接MySQLへ接続してはならない。

## 2.1 技術スタック

| 項目 | 採用技術 |
|---|---|
| 言語 | Go |
| Provider SDK | Terraform Plugin Framework |
| プロトコル | Terraform Plugin Protocol v6 |
| HTTPクライアント | net/http |
| JSON処理 | encoding/json |
| テスト | testing、httptest、terraform-plugin-testing |
| CI | GitHub Actions |
| ソース管理 | GitHub |

Go、Terraform、各ライブラリの具体的なバージョンは実装開始時に互換性を確認し、固定する。

# 3. 機能要件

## 3.1 Resources

| ID | Resource | 機能 |
|---|---|---|
| FR-01 | metadata_instance | VMメタデータの登録・参照・更新・削除 |
| FR-02 | metadata_ssh_key | SSH公開鍵の登録・参照・削除 |

SSH公開鍵については更新APIが存在しないため、属性変更時はリソース置換として扱う。

## 3.2 Data Sources

| ID | Data Source | 機能 |
|---|---|---|
| FR-03 | metadata_hypervisor | ハイパーバイザー情報取得 |
| FR-04 | metadata_network | ネットワーク情報取得 |
| FR-05 | metadata_ssh_key | 登録済みSSH公開鍵取得 |
| FR-06 | metadata_ip_addresses | ネットワーク内の登録済みIP一覧取得 |

各Data Sourceは読み取り専用とする。

## 3.3 共通機能

| ID | 機能 |
|---|---|
| FR-07 | Bearer Token認証 |
| FR-08 | HTTPクライアントによるAPI通信 |
| FR-09 | Seed URL生成 |
| FR-10 | Terraform State管理 |
| FR-11 | 入力値バリデーション |
| FR-12 | APIエラーハンドリング |
| FR-13 | タイムアウト・限定的リトライ |
| FR-14 | 外部変更の検出 |
| FR-15 | 対応可能なリソースのImport |

## 3.4 対象外

- libvirtの直接操作
- MySQLの直接操作
- ハイパーバイザーの登録・削除
- ネットワークの登録・削除
- IPアドレスの自動割り当て
- 複数NICの登録
- IPv6アドレスの割り当て
- ゲストOSへのリアルタイム設定反映
- DNSレコードの管理
- Kubernetesクラスタの構築

既存APIにない機能を独自に実装しない。
