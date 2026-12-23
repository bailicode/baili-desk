<div align="center">

<p>
  <img src="./assets/readme/hero.ja.svg" width="100%" alt="百里ワークベンチ BailiDesk — ローカルファースト、モジュール着脱式のクロスプラットフォーム・デスクトップワークベンチ" />
</p>

<p>
  <strong><a href="https://github.com/bailicode/baili-desk/releases">ダウンロード</a></strong> ·
  <strong><a href="https://desk.bailicode.com">公式サイト</a></strong> ·
  <strong><a href="https://desk-docs.bailicode.com/ja/">オンラインマニュアル</a></strong> ·
  <strong><a href="https://github.com/bailicode/baili-desk/issues">不具合報告・要望</a></strong>
</p>

<p>
  <a href="https://github.com/bailicode/baili-desk/stargazers"><img src="https://img.shields.io/github/stars/bailicode/baili-desk?style=flat-square&logo=github" alt="GitHub Stars" /></a>
  <a href="https://github.com/bailicode/baili-desk/actions/workflows/verify.yml"><img src="https://img.shields.io/github/actions/workflow/status/bailicode/baili-desk/verify.yml?style=flat-square&label=CI" alt="Verify" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-Apache--2.0-F0A32A?style=flat-square" alt="License: Apache-2.0" /></a>
  &nbsp;&nbsp;
  <a href="./README.md">简体中文</a> · <a href="./README.en.md">English</a> · <strong>日本語</strong>
</p>

<br />

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/readme/japan-v2_compressed.gif" />
  <source media="(prefers-color-scheme: light)" srcset="./assets/readme/japan-v2_compressed.gif" />
  <img src="./manual/public/images/ja/home-dashboard.webp" alt="百里ワークベンチのホームダッシュボード実機スクリーンショット" width="100%" />
</picture>

<p><sub>GitHub のダーク／ライトモードに自動対応 · アプリ内はダーク／ライト／日の出・日の入り自動切替に対応</sub></p>

</div>

---

## なぜ百里ワークベンチなのか？

30枚のブラウザタブと、それぞれ月額課金されて数百MBのメモリを常駐消費するデスクトップアプリを行き来する代わりに、**百里ワークベンチ（BailiDesk）** は **Go + Wails v2 + Vue 3** で日常の高頻度ツールをひとつのネイティブ・デスクトップワークベンチにまとめました。データはあなたの端末の中だけに留まります。

| 比較項目 | 分散したツール／ブラウザタブ | 従来の Electron アプリ | **百里ワークベンチ BailiDesk** |
| :--- | :--- | :--- | :--- |
| **実行基盤** | 多数のタブでメモリを圧迫 | Chromium 本体を丸ごと同梱 | **OS ネイティブ WebView ＋ Go 単一バイナリ** |
| **データとプライバシー** | 複数クラウドに分散・登録必須 | 多くがアカウント同期に紐付け | **100% ローカルファースト**、単一DBを `~/.bailidesk/` に保存 |
| **肥大化の制御** | ツールが増えるほど切替が煩雑 | 全機能ロードで削減不可 | **8大業務モジュールを着脱可能**、即非表示・再起動で Go サービスを解放（[ADR-0009](./docs/adr/0009-pluggable-modules.md)） |
| **ツール間連携** | リンクを手動でコピー＆ペースト | 孤立したアプリ同士で連携困難 | **`Ctrl+K` グローバル中枢**、ニュースやランキングをワンクリックでノート／TODOへ変換 |
| **費用とバックアップ** | 複数の月額サブスクリプション | 無料版は機能制限が厳しい | **Apache-2.0 無料オープンソース**、無停止ホットバックアップ内蔵 |

> オンライン使用マニュアル：[https://desk-docs.bailicode.com/ja/](https://desk-docs.bailicode.com/ja/)（全モジュールの図解ガイド、ショートカット早見表、高解像度の実機スクリーンショットを収録。ステータスバー、`Ctrl+K` コマンドパレット、「このアプリについて」ページからワンクリックでアクセスできます）

---

## 実機スクリーンショット紹介

> すべてのスクリーンショットは実稼働中のクライアントから取得しています。モジュール名をクリックするとオンラインマニュアルの詳細ページへ直接移動できます。

<table>
  <tr>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/ja/modules/dashboard">グローバルコマンドパレット（Ctrl+K）</a></b><br />
      <sub>ページ移動、ノート／タスク作成、ノート・TODO・お気に入り・AIニュース・保有資産の一括検索。</sub><br /><br />
      <img src="./manual/public/images/ja/command-palette.webp" alt="グローバルコマンドパレット" />
    </td>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/ja/modules/ai-news">AIニュースとクォータリセット監視</a></b><br />
      <sub>AIHOT 編集部厳選、注目Top 10の推移、日報／週報／月報、主要AIコーディングサービスのクォータ通知に直結。</sub><br /><br />
      <img src="./manual/public/images/ja/ainews-hot.webp" alt="AIニュース注目トピック" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/ja/modules/github-trends">GitHubランキングとリポジトリ星図</a></b><br />
      <sub>TrendShift 6周期ランキングの内蔵収集、順位推移、複数モデルAI解説、星図、リポジトリお気に入り。</sub><br /><br />
      <img src="./manual/public/images/ja/trend-atlas.webp" alt="GitHubリポジトリ星図" />
    </td>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/ja/modules/todo">TODO、チェックイン、カウントダウンと修練</a></b><br />
      <sub>リスト／カンバン／ツリー、集中タイマー、西暦・旧暦カウントダウン、習慣ヒートマップ、霊石・修為台帳、バッジウォール。</sub><br /><br />
      <img src="./manual/public/images/ja/todo-board.webp" alt="TODOカンバン" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/ja/modules/notes">自由記述Markdownノート</a></b><br />
      <sub>リアルタイムプレビュー、自動目次、タグ全文検索、ローカル画像分離保存、ニュース・ランキングからのワンクリック変換。</sub><br /><br />
      <img src="./manual/public/images/ja/notes-editor.webp" alt="Markdownノートエディタ" />
    </td>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/ja/modules/investment">投資管理と個銘柄リサーチデスク</a></b><br />
      <sub>複数プラットフォームの保有資産と基準価額スナップショット、市場バロメーター、セクターヒートマップ、騰落追跡付きAI投研記録。</sub><br /><br />
      <img src="./manual/public/images/ja/stock-detail.webp" alt="個銘柄リサーチデスク" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/ja/modules/health">健康管理と複数画面の強制休憩</a></b><br />
      <sub>座りすぎ／水分補給／目の休憩のずらしスケジュール、複数モニター強制ロックと全キー遮断、アイドル検知リセットと7日統計。</sub><br /><br />
      <img src="./manual/public/images/ja/health-overview.webp" alt="健康管理の概要" />
    </td>
    <td width="50%" valign="top">
      <b><a href="https://desk-docs.bailicode.com/ja/modules/music">音楽モジュールとDLNAキャスト</a></b><br />
      <sub>音楽の発見、没入型の逐語歌詞、再起動をまたぐ再生再開、非表示にできる下部常駐プレーヤーバー、LAN内DLNAキャスト。</sub><br /><br />
      <img src="./manual/public/images/ja/music-player.webp" alt="音楽プレーヤー画面" />
    </td>
  </tr>
</table>

<details>
<summary><b>展開して表示：システムツール（プロセス／通信量）、ライトテーマ、モジュール着脱設定のスクリーンショット</b></summary>

<br />

<table>
  <tr>
    <td width="50%"><b>プロセス監視とAIソフトウェア名注記</b><br /><img src="./manual/public/images/ja/system-processes.webp" alt="プロセス監視" /></td>
    <td width="50%"><b>物理NICのリアルタイム通信量とTCP接続</b><br /><img src="./manual/public/images/ja/system-traffic.webp" alt="通信量監視" /></td>
  </tr>
  <tr>
    <td width="50%"><b>ライト（紙感）テーマ</b><br /><img src="./manual/public/images/ja/theme-light.webp" alt="ライトテーマ" /></td>
    <td width="50%"><b>モジュール着脱とワークスペース設定</b><br /><img src="./manual/public/images/ja/settings-workspace.webp" alt="モジュール着脱設定" /></td>
  </tr>
</table>

</details>

<details>
<summary><b>展開して表示：全10ナビゲーショングループの機能一覧</b></summary>

<br />

左側ナビゲーションは8つの業務グループをモジュールごとに独立してオン／オフできます（即時に入口を非表示にし、次回起動時にバックエンドサービスを完全にアンロードします。[ADR-0009](./docs/adr/0009-pluggable-modules.md) を参照）。「ホームダッシュボード」と「システム管理」は常に表示されます：

| グループ | ページと機能 |
| --- | --- |
| **ホームダッシュボード** | 毎日の詩、今日のタスク、チェックイン進捗、期限間近のカウントダウン、AIニュース速覧、再生中カード、市場バロメーター概要、PC全体とワークベンチ自身のリソース使用量（ワークセットメモリ／CPU／GPU） |
| **AIニュース** | 最新のAIニュース、本日のAI日報、注目AIイベントの追跡、モデルとクォータリセットの監視（デスクトップ通知に対応、AIHOT 公開APIへ直接接続しキャッシュを利用） |
| **TODO** | 階層化タスクと集中タイマー、統計レポート、独立した習慣チェックイン（後追記／マイルストーン付与に対応）、西暦・旧暦カウントダウン（繰り返し・多段階トレイ通知対応、[ADR-0011](./docs/adr/0011-countdown-module.md) を参照）、カレンダー概要、修行境界／霊石／修為の台帳、ご褒美の交換とバッジウォール |
| **ノート** | Markdown自由記述ノート、タグ検索、ローカル画像アセットの管理（`notes/assets/`）、ゴミ箱、およびモジュール横断の「ノートに変換」連携 |
| **投資管理** | 保有資産の管理と収益追跡、過去の基準価額スナップショット、保有資産分析レポート；株式市場の読み取り専用投研ワークベンチ（市場バロメーター、市場区分と概念テーマ、24時間ニュース、全市場スクリーニング、ウォッチリスト、個銘柄リサーチデスク、株式AI投資調査記録） |
| **健康管理** | 座りすぎ／水分補給／目の休憩とカスタムリマインダーの複数タスクスケジュール（間隔ループ／毎日指定時刻）、複数アラームの動的ずらしによる連鎖休憩の防止、複数画面の強制ロックとグローバルキーボード遮断、ロック中のメディア処理、3種類の内蔵通知音とカスタム音声、インテリジェントなアイドル検知リセットと直近7日間の休憩統計 |
| **音楽モジュール** | 音楽の発見、再生ページ（逐語歌詞）、プレイリスト、検索、お気に入りの曲、下部に常駐するプレーヤーバー、再起動をまたぐ再生再開、LAN内のDLNAキャスト |
| **GitHubランキング** | TrendShift 6種類の周期ランキング（今日／週／月／年／リアルタイム言及／GitHubトレンド）＋リポジトリ星図＋リポジトリのお気に入り；内蔵Goコレクター、複数モデルによるAI中国語解説、過去順位のコンテキストを搭載 |
| **システムツール** | 物理NICの重複除去によるリアルタイム通信量波形とプロセス別TCP接続、プロセス監視（AIによるソフトウェア名注記）、ポート使用状況、GPU監視とハードウェア仕様 |
| **システム管理** | 基本設定（複数モデルAIの候補とレート制限時の切り替え、モジュールのオン／オフ、日の出・日の入り自動テーマ切り替え、AIニュース通知、ワークベンチデータのホットバックアップと復元）、このアプリについて |

</details>

---

## ダウンロードと2分クイックスタート

[**GitHub Releases**](https://github.com/bailicode/baili-desk/releases) からお使いのプラットフォーム向けビルド済みパッケージをダウンロードできます（**Windows / macOS / Linux × 2アーキテクチャ、計6ターゲット・10成果物**）：

| プラットフォーム | アーキテクチャ | 推奨インストーラー | ポータブル／アーカイブ |
| :--- | :--- | :--- | :--- |
| **Windows** | `amd64` (x64) / `arm64` | `BailiDesk-windows-<arch>-Setup.exe` | `BailiDesk-windows-<arch>.zip` |
| **macOS** | `arm64`（Apple Silicon M シリーズ） / `amd64`（Intel） | `BailiDesk-macos-<arch>.dmg` | `BailiDesk-macos-<arch>.zip` |
| **Linux** | `amd64` (x86_64) / `arm64` (aarch64) | — | `BailiDesk-linux-<arch>.tar.gz`（実行ファイル、`BailiDesk.desktop`、アイコンを含む） |

### 初回起動時のヒント

- **Windows**：WebView2 Runtime が必要です（Windows 11 は標準搭載）。インストーラー版とポータブル版は `%USERPROFILE%\.bailidesk\` を共用し、アンインストール時もデータは保持されます。
- **macOS**：現行バージョンは Apple の公証署名を行っていません。初回起動時に Gatekeeper にブロックされた場合は、右クリックして「開く」を選ぶか、ターミナルで一度だけ以下を実行してください：
  ```bash
  xattr -cr /Applications/BailiDesk.app
  ```
- **Linux**：実行前に `libgtk-3` と `libwebkit2gtk-4.1` をインストールしてください（Ubuntu / Debian）：
  ```bash
  sudo apt install libgtk-3-0t64 libwebkit2gtk-4.1-0
  # t64 パッケージ名がない旧版 Ubuntu / Debian では libgtk-3-0 を使用
  ```
- **自動更新**：既定で有効。起動約10秒後とその後6時間ごとに GitHub の最新安定版を確認します。確認後にダウンロードし、Release 同梱の `SHA256SUMS.txt` で検証してインストール・再起動します。**「基本設定 → モジュールとUI」** から無効化できます。

### 2分クイックスタート

1. **`Ctrl+K`（macOS は `⌘K`）を押す**：ページ移動、ノート／タスク作成、DB全体の横断検索、オンラインマニュアルへのジャンプがすぐに行えます。
2. **ワークベンチをスリム化**：`システム管理 → 基本設定 → モジュールとUI` で不要なモジュールをオフにすると、入口が即非表示になり次回起動時にバックエンドサービスが解放されます。
3. **必要に応じてAIモデルを接続（任意）**：`基本設定 → AIモデル` に OpenAI 互換 / Anthropic / Gemini のキーを入力すると、ランキングAI解説・プロセス名注記・株式AI投研が解放されます。キー未設定でもすべてのローカル中核機能を利用できます。

---

## ローカルファースト設計とモジュール間連携

<p align="center">
  <img src="./assets/readme/workbench-flow.ja.svg" width="100%" alt="百里ワークベンチのモジュール間連携とローカルファースト保存ループの図解" />
</p>

- **送信ゼロ・アカウント不要**：すべての個人データ、API Key、ログイン認証情報は端末内の `~/.bailidesk/`（Windows では `%USERPROFILE%\.bailidesk\`）のみに保存され、インストールディレクトリには書き込みません。本プロジェクトはユーザーデータを収集・送信しません。
- **無停止ホットバックアップ**：SQLite の `VACUUM INTO` を使用し、作業を中断せずに完全なZIP（ワークベンチDB＋`config.yaml`＋`notes/assets/`）をバックグラウンドでエクスポートします。
- **ロールバック可能な安全復元**：復元は起動時のステージング置換方式を採用し、誤操作時に戻せる安全ロールバック用コピーを保持します。

<details>
<summary><b>展開して表示：~/.bailidesk/ ローカルディレクトリ構造と設定読み込み優先順位</b></summary>

<br />

すべての可変データは現在のユーザーのホームディレクトリ `~/.bailidesk/`（Windows では `%USERPROFILE%\.bailidesk\`）に一元配置されます：

```text
~/.bailidesk/
├── baili-desk.db              # ワークベンチDB：設定／鍵／ノート／TODO／修練／チェックイン／カウントダウン／投資／お気に入り／ランキング
├── config.yaml                # ローカル設定（設定ページの保存で trendshift と db セクションへ書き戻し）
├── process-names.zh.json      # プロセス名注記キャッシュ
├── notes/assets/              # ノートが参照するローカル画像アセット
├── backups/                   # エクスポートしたホットバックアップと復元用ステージング
├── logs/                      # baili-desk.log / crash.log / startup.log
└── .migration.json            # 旧レイアウト自動移行のマーカー
```

設定の読み込み順序（後者が前者を上書きします）：

1. 内蔵の既定値；
2. 設定ファイル：`--config` で明示指定したもの、なければ `~/.bailidesk/config.yaml` → `./config.yaml` → `./configs/config.yaml` の順に検索；
3. 環境変数（プレフィックス `BAILI_WORK_`、階層は `_` で連結、例：`BAILI_WORK_DB_SQLITEPATH`）。

初回起動時に `~/.bailidesk/config.yaml` が存在しない、または空の場合、内蔵テンプレート `internal/config/config.example.yaml` から自動生成されます。UI テーマ、モジュールのオン／オフ、AI 候補、暗号化鍵などの実行時設定は、ワークベンチDB の `settings`／`secrets` テーブルに一元保存されます。

</details>

---

## よく使うショートカット

| 操作／ショートカット | 動作 |
| --- | --- |
| `Ctrl + K` / `⌘K` | グローバルコマンドパレットを開く（ページ移動、ノート／タスク作成、モジュール横断検索） |
| `Ctrl + B` / `⌘B` | 左側ナビゲーションバーを折りたたむ／展開する（折りたたみ時はホバーサブメニューに対応） |
| `Ctrl + W` / `⌘W` / マウス中クリック | 現在または指定のタブを閉じる（ホームは固定で閉じられません） |
| `Ctrl + ,` / `⌘,` | 「システム管理 → 基本設定」をすばやく開く |
| `Ctrl + Tab` / `Ctrl + 1..9` | 前後または指定番号のタブへ切り替える |
| タブの右クリック／ドラッグ | 現在／ほか／すべて／左側／右側を閉じる；ドラッグで並べ替え |

---

## よくある質問（FAQ）

<details>
<summary><b>使わないモジュール（投資や音楽など）は裏でメモリを消費し続けますか？</b></summary>

いいえ。「システム管理 → 基本設定」で対象モジュールをオフにすると入口が即非表示になり、次回再起動時には Go 側で該当サービスやバックグラウンドタスクを初期化しません（[ADR-0009](./docs/adr/0009-pluggable-modules.md) を参照）。既存データは削除されず安全に保持されます。

</details>

<details>
<summary><b>AI API Key を設定しなくても普通に使えますか？</b></summary>

はい、問題なく使えます。ダッシュボード、TODO／チェックイン／カウントダウン、Markdownノート、健康強制休憩、音楽DLNAキャスト、システム監視、基本的な相場やランキング閲覧はすべて AI Key 不要です。AI Key が呼ばれるのは、AIランキング解説・株式詳細投研・プロセス名注記を実行するときだけです。

</details>

<details>
<summary><b>新しいPCへデータを移行するにはどうすればいいですか？</b></summary>

設定ページで「ホットバックアップをエクスポート」してZIPを作成し、新しいPCで BailiDesk をインストールしてそのZIPをインポート・再起動してください（または `~/.bailidesk/` ディレクトリをそのまま移行することもできます）。

</details>

<details>
<summary><b>macOS で「開発元を確認できない」「壊れている」と表示された場合は？</b></summary>

現行の配布パッケージは Apple 公証署名を行っていません。アプリを右クリックして「開く」を選択するか、ターミナルで `xattr -cr /Applications/BailiDesk.app` を一度実行すれば正常に起動します。

</details>

---

## 開発者ガイド

<details>
<summary><b>展開して表示：技術スタック、ソースビルド、CLI引数、画面トポロジ、拡張開発</b></summary>

### 技術スタック

デスクトップ側は **Go + Wails v2**（`github.com/wailsapp/wails/v2` v2.17.3）で、CLI／設定／ログには `spf13/cobra`、`spf13/viper`、`rs/zerolog`、ローカルワークベンチDBには純Go・CGO不要の `modernc.org/sqlite`（`samber/lo` と併用）を使用します。フロントエンドは **Vue 3**（`<script setup lang="ts">`）＋ Pinia ＋ Vite で、UIと可視化には Element Plus（`src/plugins/element-plus.ts` で必要に応じて登録）、TailwindCSS、ECharts を用います。

### 前提条件

- **Go 1.26+**（`go.mod` の `go 1.26.12` と一致）
- **Node.js 18+**（CI では Node 22 を使用）
- **Wails CLI v2.17.3**（`go.mod` と厳密に同一バージョンであること）：
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.3
  ```
- **プラットフォームごとのシステム依存関係**：
  - **Windows**：WebView2 Runtime（Windows 11 に標準搭載）
  - **macOS**：Xcode Command Line Tools（`xcode-select --install`）、Apple Silicon（`arm64`）と Intel（`amd64`）に対応
  - **Linux**：GTK3 と WebKit2GTK 4.1 の開発ライブラリ（Ubuntu 24.04 / Debian：`sudo apt install pkg-config build-essential libgtk-3-dev libwebkit2gtk-4.1-dev`）、ビルド時に `-tags webkit2_41` を付与

### 開発とビルド

```bash
# 開発モード（ホットリロード；Windows では scripts/dev.cmd、macOS / Linux では ./scripts/dev.sh）
wails dev

# 本番プログラムをビルド（Windows では scripts/build.cmd、macOS / Linux では ./scripts/build.sh）
# Windows / macOS:
wails build
# macOS で Apple Silicon / Intel アーキテクチャを指定：
wails build -platform darwin/arm64
CGO_CFLAGS="-arch x86_64" CGO_LDFLAGS="-arch x86_64" wails build -platform darwin/amd64
# Linux（WebKit2GTK 4.1）：
wails build -tags webkit2_41

# ローカル全項目セルフチェック（規約ゲート＋go vet/test＋vue-tsc＋test＋vite build）
./scripts/check.ps1
```

### フロントエンドのみのビルドとブラウザプレビュー

```bash
cd frontend
npm install
npm run build      # 成果物は ../internal/web/dist に出力され、Go embed で使用される
npm run dev        # ブラウザのみのプレビューモード（api/preview-*.ts のフォールバックデータを自動有効化）
```

> フロントエンドの Vite `outDir` は `../internal/web/dist` を指します。`go:embed` が `..` パスをサポートしないためです。

### デスクトップ画面の5領域トポロジとビューキャッシュ

```text
┌────────────┬──────────────────────────────────────────────────────────────┐
│            │ TabBar         複数タブ＋右クリックメニュー＋ドラッグ並べ替え │
│ AppSidebar ├──────────────────────────────────────────────────────────────┤
│ ブランド行＋│ ViewContainer  コンテンツ領域（重み付き KeepAlive キャッシュ） │
│ 2段階ナビ＋ │                                                              │
│ 集中タイマー│              [Ctrl+K] CommandPalette オーバーレイ            │
│            ├──────────────────────────────────────────────────────────────┤
│            │ PlayerBar      下部常駐プレーヤーバー（非表示でも再生は継続） │
├────────────┴──────────────────────────────────────────────────────────────┤
│ AppStatusBar  現在のビュー／PCリソース／プレーヤー切替／トレイと終了        │
└───────────────────────────────────────────────────────────────────────────┘
```

ビューコンテナは重み付き `<KeepAlive>` とアイドル休眠（`ViewContainer.vue` の `touchWeightedTabCache`／`evictIdleTabs`）を採用し、`useTabActive` と連携して切替時にポーリング停止と ECharts インスタンス破棄を行います。未保存の下書きは `stores/drafts.ts` が保護します。

### コマンドライン引数

```bash
BailiDesk --help                 # コマンド一覧を表示
BailiDesk --config ./my.yaml     # 設定ファイルを指定
BailiDesk --debug                # デバッグモード（ログレベルを debug に下げる）
BailiDesk version                # バージョン情報を出力
```

### オンラインマニュアルと正式パッケージング・リリース

- **オンライン使用マニュアル**：マニュアルソースは `manual/`（VitePress）にあり、`main` へのプッシュ時に [cf-pages-manual.yml](./.github/workflows/cf-pages-manual.yml) で Cloudflare Pages（[desk-docs.bailicode.com](https://desk-docs.bailicode.com)）へ自動デプロイされます。[pages.yml](./.github/workflows/pages.yml) による GitHub Pages とのデュアル配信にも対応しています。
- **CI 正式パッケージング**：GitHub Actions（[.github/workflows/build.yml](./.github/workflows/build.yml)）が自動実行し、Windows / macOS / Linux × 2アーキテクチャ（計6ターゲット・10成果物）をカバーします。
- **タグ付けリリース**：`git tag v1.1.0 && git push origin v1.1.0` で6ターゲットすべてを自動ビルドし、GitHub Release を作成して10個のアセットをアップロードします。
- **ローカルで Windows インストーラーを生成**：`scripts\dev.cmd build installer`（または `make package`）を実行します。Inno Setup 6（`iscc`）と `build/installer.iss` が必要です。成果物ディレクトリには `SHA256SUMS.txt` も同時生成されます（アプリは `build/bin/`、インストーラーは `build/Output/`）。

### 拡張ガイド

- **新しいページを追加**：`frontend/src/views/` にコンポーネントを作成 → `frontend/src/views/registry.ts` で `defineAsyncComponent` による遅延ロードとして登録 → Go 側の `internal/navigation/defaults.go` または該当モジュールの `Nodes()` に同じ `viewKey` のページノードを宣言（トップレベルモジュールを追加する場合は `internal/modules` にも登録、[ADR-0009](./docs/adr/0009-pluggable-modules.md) を参照）。未登録の `viewKey` は `PlaceholderView` にフォールバックし白画面にはなりません。使用した Element Plus コンポーネント／アイコンは `frontend/src/plugins/element-plus.ts` に追加してください。
- **新しい Go API を追加**：`internal/app/` で `*App` にエクスポートメソッドを追加 → `wails generate module` で `frontend/wailsjs/` を同期 → `frontend/src/api/` のラッパーからバインディングを呼び出します。**ローカルサービスへ `fetch` で直接接続しないでください**。

### GitHubランキング（TrendShift）モジュールの説明

サイドバーの「GitHubランキング」グループには計8ページがあります：

- **6種類の周期ランキング**（共通で `TrendListView.vue` を使用）：今日ランキング（`trend-daily`）、週間ランキング（`trend-weekly`）、月間ランキング（`trend-monthly`）、年間ランキング（`trend-yearly`）、リアルタイム言及（`trend-live-mentions`）、GitHubトレンド（`trend-github-trending`）；
- **リポジトリ星図**（`trend-atlas`）と**お気に入り**（`trend-favorites`）。

データフロー：内蔵Goコレクター `internal/collector` が trendshift.io の6ランキングを取得してワークベンチDB の `snapshots` テーブルに書き込み、AI解説は `repo_profiles` テーブルへ、`internal/trendshift` はワークベンチDB を直接読み出して過去コンテキスト（`is_new`、`times_listed`、`prev_rank`、`rank_change`、`last_seen_date`）を計算します。

### 規約と参考ドキュメント

ドメイン用語は [docs/GLOSSARY.md](./docs/GLOSSARY.md)、アーキテクチャ決定記録は [docs/adr/](./docs/adr/) を参照してください。

</details>

---

## コミュニティ・ライセンス・コンプライアンス声明

- 著者：**百里（bailicode）** · 製品サイト：[desk.bailicode.com](https://desk.bailicode.com) · 連絡先メール：[hi@bailicode.com](mailto:hi@bailicode.com)
- バグや新機能のアイデアがあれば [GitHub Issue](https://github.com/bailicode/baili-desk/issues) へどうぞ。セキュリティ脆弱性は [SECURITY.md](./.github/SECURITY.md) に従って非公開で報告してください。
- **オープンソースライセンス**：本プロジェクトの自社開発ソースコードは [**Apache License 2.0**](./LICENSE) で公開されています（`Copyright 2026 百里 (bailicode)`）。再配布または派生成果物は第4(d)条に従い [**NOTICE**](./NOTICE) の帰属声明を保持してください。名称およびオリジナルアイコンは第6条に基づき作者に帰属します。
- **第三者境界**：完全な第三者著作権、上流 `NOTICE` 抜粋、API規約の境界については [**THIRD_PARTY_NOTICES.md**](./THIRD_PARTY_NOTICES.md) を参照してください。外部データはユーザー端末で必要時にのみ直接取得され、本リポジトリは第三者生データをホスト・ミラー・再配布しません。
- **免責事項**：本ソフトウェアは無料・オープンソースで「現状のまま（AS IS）」提供されます。相場やAI投資調査分析は**絶対にいかなる投資助言も構成しません**。健康リマインダーは**いかなる医学的診断または治療の助言も構成しません**。厳格ロックやプロセス終了は高権限のシステム操作を伴うため慎重にご利用ください。全文は [**DISCLAIMER.md**](./DISCLAIMER.md)（アプリ内「システム管理 → このアプリについて」でもオフライン閲覧可）を参照してください。

<div align="center">

<br />

<a href="https://www.star-history.com/#bailicode/baili-desk&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=bailicode/baili-desk&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=bailicode/baili-desk&type=Date" />
    <img alt="BailiDesk Star History Chart" src="https://api.star-history.com/svg?repos=bailicode/baili-desk&type=Date" width="600" />
  </picture>
</a>

</div>

<br />

<details>
<summary><b>展開して表示：参考プロジェクト、外部データソースの遵守境界と免責条項全文の要点</b></summary>

### 1. 参考にしたプロジェクト

| プロジェクト | ライセンス | 説明 |
| --- | --- | --- |
| [Health Reminder（健康办公助手）](https://github.com/kaima2022/Health-reminder) | MIT（`Copyright (c) 2025 健康办公助手项目组`） | 本プロジェクトの健康管理モジュールにおける複数タスクスケジュール、全画面強制休憩、strict モード、アイドル検知リセット、メディア処理といった製品思想とインタラクション設計は本プロジェクトを参考にしています。コードは Go + Wails + Vue 3 で独立して書き直しており、元プロジェクトのソースコードや音声アセットはコピーしていません。 |
| [NeteaseCloudMusicApiEnhanced](https://github.com/NeteaseCloudMusicApiEnhanced/api-enhanced) | MIT | [ADR-0003](./docs/adr/0003-go-direct-netease-api.md) における音楽モジュールの技術選定の参考のみに使用し、そのコードや Node.js ランタイムは導入していません。 |

### 2. 外部データソースとサードパーティサービス

以下の外部サービスはいずれもユーザーの端末上で実行時に必要に応じて直接リクエストされるものであり、本リポジトリは第三者生データを一切ホスト、ミラー、再配布しません：

| ソース／サービス | 該当モジュール | ライセンスと利用範囲 |
| --- | --- | --- |
| [AIHOT](https://aihot.news/)（[利用規則](https://aihot.news/terms)） | AIニュース、日報／週報／月報、ホットトピックとクォータリセット | AIHOT Public Usage Rules（オープンソースデータではありません）に準拠：**個人・公益の非商業利用および組織内部利用は無料**；**対外商業製品、有料サービス、公開ミラー、モデル学習には事前の書面による承認が必要**です（出典を明記するだけでは商業利用の許諾になりません）。クライアントは gzip、ETag/304、Cache-Control、レート制限の規則を遵守し、元の情報源と AIHOT の規約リンクを保持します。 |
| [TrendShift](https://trendshift.io/)（[利用規約](https://trendshift.io/tos)） | GitHubランキング（6ランキングのスナップショットとリポジトリ星図） | ランキング、トレンド分析、編纂内容は TrendShift の知的財産です。ローカルでの低頻度更新と個人の閲覧・研究用のローカルDB保存に限定され、**生のランキングデータの公開ミラー、転売、再配布は禁止**です。各オープンソースリポジトリの著作権はそれぞれのメンテナーに帰属します。 |
| [zread.ai](https://zread.ai/) | リポジトリのAI解説速覧と外部リンク | `robots.txt`（`use=reference, ai-train=no`）を遵守し、必要に応じたリアルタイムプレビューのみでDB保存せず、モデル学習にも使用せず、元サイトの全文リンクを保持します。 |
| [诗泉 / chinese-poetry-api](https://github.com/palemoky/chinese-poetry-api)（[poetry.palemoky.com](https://poetry.palemoky.com/)） | ホームの「毎日の詩」カード | オンラインのランダム漢詩APIを低頻度のHTTP GET で呼び出すのみで、GPL-3.0 のサーバーサイドソースコードを埋め込んだりリンクしたりしていません。元の漢詩データは [chinese-poetry](https://github.com/chinese-poetry/chinese-poetry) に由来します。 |
| [GitHub REST API](https://api.github.com/) | 住所による手動リポジトリ保存時のフォールバックメタデータ | GitHub の利用規約と未認証時のレート制限（60回／時）を遵守します。 |
| 東方财富 / 天天基金 / 新浪财经 / 腾讯财经 | 投資管理、A株株式市場と金融速報 | 公開Webの相場・ニュースエンドポイントであり、生データの著作権は各データ提供者および取引所に帰属します。**個人の閲覧と研究のみに限定し、商業的再配布は禁止。データは参考用であり、いかなる投資助言も構成しません**。 |
| 网易云音乐（[chaunsin/netease-cloud-music](https://github.com/chaunsin/netease-cloud-music) 経由） | 音楽のオンライン再生とLAN内DLNAキャスト | 依存ライブラリは MIT ですが、ライブラリ作者は明示的に **「個人の学習目的のみに使用し、商業目的または違法な目的に使用しないでください」** と宣言しています。ユーザー自身のアカウントによるログイン後のオンライン再生のみをサポートし、オフラインダウンロードや著作権／VIP 制限の回避は行いません。 |
| [ipwho.is](https://ipwho.is/) / [ipapi.co](https://ipapi.co/) ＋ NOAA 太陽位置アルゴリズム | 日の出・日の入り自動テーマ切り替え | おおよその緯度・経度のみを照会してローカルにキャッシュし、無料枠の制限を遵守します。NOAA の太陽位置計算式はパブリックドメインです。 |

### 3. オープンソースライセンスとブランドに関する声明

- **ライセンスの範囲**：[Apache License 2.0](./LICENSE) は本プロジェクトのオリジナルソースコードのみをカバーし、上記の第三者オンラインデータ、ウェブサイトコンテンツ、音声ストリーミング、外部サービスには**適用されません**。本プロジェクトのバイナリに組み込まれる Go／フロントエンドのオープンソース依存関係はすべて MIT / Apache-2.0 / BSD の寛容ライセンスです（詳細は [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md) を参照）。
- **商標と個人IPの保護**：Apache-2.0 第6条に基づき、「百里觅码」「百里工作台」「BailiDesk」の名称およびオリジナルアイコンは作者 **百里（bailicode）** に帰属します。改変版を再配布する場合は [NOTICE](./NOTICE) を保持し、公式名義を冒用して公開・宣伝してはなりません。

### 4. 免責事項（Disclaimer）の核心原則

完全な条項は **[DISCLAIMER.md](./DISCLAIMER.md)** をお読みください（ソフトウェア内の「システム管理 → このアプリについて」ページでもオフラインでいつでも全文を確認できます）。本ソフトウェアを使用することで、以下の核心原則を理解し同意したものとみなされます：

1. **現状のまま提供**：本ソフトウェアは無料でオープンソースであり、「現状のまま（AS IS）」で提供され、明示または黙示のいかなる保証も行いません。本ソフトウェアの使用または使用不能により生じる直接・間接の損失はすべて利用者自身が負担します。
2. **第三者インターフェースと非商業利用の境界**：オープンソースライセンスは第三者データインターフェースの商業利用許諾を意味しません。統合されている AIHOT、TrendShift、金融相場、网易云音乐などのサービスはそれぞれの規約に拘束され、対外商用利用や公衆ネットワークでの再配布が必要な場合は、先に対応するサービス提供者の書面による承認を取得するか、該当モジュールを削除してください。
3. **投資助言・医療助言ではない**：株式／投資信託の相場、テクニカル指標、AI投資調査分析には遅延や誤差があり得るため、**絶対にいかなる投資助言も構成しません**。健康管理の定時リマインダーは日々の補助にすぎず、**いかなる医学的診断または治療の助言も構成しません**。
4. **システム高権限操作のリスク**：健康管理の厳格ロック（グローバルキーボードフック `WH_KEYBOARD_LL`）とシステム監視のプロセス強制終了機能はシステムレベルの操作を伴います。重要な作業を行っていない環境で慎重に使用し、利用者自身で確認してください。
5. **ローカルデータとプライバシー**：すべての個人データ、API Key、ログイン認証情報はこの端末の `~/.bailidesk/` にのみ保存され、本プロジェクトはユーザーデータを収集もアップロードもしません。端末の安全を適切に保護し、定期的にホットバックアップを取得してください。
6. **権利侵害の報告と連絡先**：本プロジェクトの引用やインターフェース呼び出しに不適切な点があると権利者が判断した場合は、**[hi@bailicode.com](mailto:hi@bailicode.com)** まで連絡するか [GitHub Issue](https://github.com/bailicode/baili-desk/issues) を提出してください。確認後、速やかに修正または取り下げます。

</details>
