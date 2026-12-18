# 動画・Wallpaper Engine 対応の設計案

CLI と Kamimusubi の連携設計。実装済みの CLI 操作は [Commands](Commands.md#wallpapers-and-themes)、選択画面は [Desktop](Desktop.md#wallpapers-and-themes) を参照。

**追加しただけでは壁紙を切り替えない。** 画像・動画は今まで通りフォルダに置ける。Workshop の作品は URL または ID を指定して SteamCMD で取得し、購読も自動更新もしない。どの経路でも同じ一覧から選べるようにする。

## 操作と責務

既存の Go CLI に `wallpaper` を追加し、Kamimusubi の選択画面とターミナルで同じ処理を呼ぶ。再生は導入済みの `skwd-paper-v2`、配色とフックは既存の `theme` が担当する。初版は追加の常駐プロセスやデータベースを持たず、ファイルから一覧を復元できるようにする。

Skwd Deck のデーモンに一覧・監視・取得を一任する案もある。現状の [install.sh](../install.sh) では Deck は Drawing 用の任意依存で、ログイン時の復元は [Mikahayahi のサービス](../base/.config/systemd/user/mikahayahi-wallpaper-restore.service) が担当する。まずはこの構成を維持する。一覧を開くたびの走査が重くなったら、独自の監視や DB を追加する前に Deck の利用を再検討する。

| 操作案 | 結果 |
| --- | --- |
| `mikahayahi wallpaper add ~/Downloads/lake.jpg` | 選択中の壁紙フォルダへコピーし、追加した1件のサムネイルを作る |
| `mikahayahi wallpaper add --link /mnt/media/waves.mp4` | 大きな動画や手元のプロジェクトディレクトリをシンボリックリンクで追加する |
| `mikahayahi wallpaper workshop fetch 'https://steamcommunity.com/sharedfiles/filedetails/?id=1234567890'` | URL から ID を取り出して取得する。数字だけでも同じ動作 |
| `mikahayahi wallpaper workshop update 1234567890` | 指定した作品だけを再取得する。適用中なら次に適用するまで表示は変えない |
| `mikahayahi wallpaper list --json` | メタデータと既存キャッシュのパスを返す。変換も通信もしない |
| `mikahayahi wallpaper thumbs --missing` | 大量に配置した後、未生成・更新分をまとめて処理する |
| `mikahayahi wallpaper set workshop:1234567890` | ID またはローカルパスから選び、全出力に適用して配色を更新する |
| `mikahayahi wallpaper status --json` | 保存済みの選択、表示中の各出力、配色用画像、代替表示の有無を区別して返す |

ID は説明用。Kamimusubi には「ファイルを追加」「Workshop から取得」を用意する。取得中は進捗を表示し、成功時にその項目を選択状態にする。実際の切り替えは「適用」で行う。失敗時は入力を残して再試行できるようにする。

## どこから何を読み込むか

- ローカルのルートは `MIKAHAYAHI_WALLPAPER_DIR` → `wallpaper.directory` → `~/Pictures/Wallpapers` の順に決める。既存の[リンク追跡・循環検出](../lib/mikahayahi-cli/internal/theme/scan.go)を共有する。フォルダを切り替えても、Workshop の取得済み作品は独立して残す。
- 画像は現行の PNG・JPEG・WebP・JXL を維持。動画はまず MP4・WebM・MKV・MOV を対象にし、実際にデコードできるかは別途判定する。通常の `add` は一時ファイルから上書きなしで公開する。同名の別ファイルはエラー、同じ実体は既存項目を返す。プロジェクトの追加はディレクトリ単位の `--link` または直接配置を使う。
- `project.json` を持つディレクトリで再帰を止め、1作品として扱う。内部の動画や `preview.jpg` は一覧・ランダム選択・Drawing の対象に混ぜない。壊れたプロジェクトでも内部には降りず、理由を表示する。
- Wallpaper Engine は `scene` と `video` を対象にする。前者はシーンパッケージ、後者は `file` の実体を確認する。参照先はリンク解決後も作品内に限定する。`web`・`application` は非対応。プリセットは依存先が揃う場合のみ解決し、欠落時は必要な ID を知らせる。循環と過剰な深さは拒否する。

### Workshop から購読せずに取得する

1. 正の10進整数、または `steamcommunity.com` の `sharedfiles/filedetails`・`workshop/filedetails` の URL を受け取る。ID の重複、範囲外、別の App ID は拒否する。URL 自体にはアクセスせず、正規化した ID だけを SteamCMD に渡す。
2. `steamcmd` は取得時のみ必要。Wallpaper Engine を所有するアカウントで初回のログインと Steam Guard を端末で済ませる。CLI はアカウント名と認証済みセッションを使い、パスワードや確認コードを保存・記録しない。認証切れは再ログインが必要なエラーとして返す。
3. ダウンロード専用のロックで SteamCMD を直列化する。テーマのロックは使わない。引数は配列で渡す。下記の `STAGE` は取得ごとに作る空の専用ディレクトリで、通常の Steam ライブラリと分ける。

   ```text
   steamcmd +force_install_dir STAGE +login USER +workshop_download_item 431960 ID +quit
   ```

4. 終了結果と `STAGE/steamapps/workshop/content/431960/ID/` の内容を検証する。作品名を保存先に使わない。検証済みのディレクトリを `$XDG_DATA_HOME/mikahayahi/wallpapers/workshop/ID` に公開する。更新は同一ファイルシステム上で旧版と入れ替え、中断・認証失敗・容量不足で既存版を壊さない。ステージング領域は走査対象外。
5. 同じ ID を再度 `fetch` したら取得済みの項目を返す。更新は `update` に限定する。購読 API、Steam クライアントへの自動切替、ログイン時のネットワークアクセスは使わない。初版では Workshop 内検索やコレクションの一括取得は扱わない。

## サムネイルをいつ生成するか

| タイミング | 待つ処理 | 後から行う処理 |
| --- | --- | --- |
| ログイン・復元 | 現在の1件と保存済み静止画を確認 | 一覧の一括変換は行わない |
| `add`・`fetch`・`update` | 1件を検証して公開 | 同じコマンドがその1件を変換。変換だけ失敗したら追加済みとして警告する |
| 選択画面を開く・再読込 | ファイル情報とキャッシュの有無を返す | 選択中、画面内、前後の順に欠けた分を要求する |
| フォルダに直接配置 | 次の再読込または開き直しで検出 | 通常の表示範囲と同じ規則を使う |
| 適用 | 選んだ1件の配色用静止画を確保 | ほかのサムネイルの完成は待たない |

一覧カードには現行と同じ **520×320 WebP** を使う。大きなプレビュー・配色・ロック画面には、切り抜いていない**代表画像**を使う。カードの切り抜きによって配色が変わるのを防ぐ。

| 入力 | カードの元画像 | 適用時の代表画像 |
| --- | --- | --- |
| 静止画 | `vipsthumbnail` で縮小 | 元画像 |
| 通常の動画・WE の video | `capture-scenes` で約1秒地点を取得。WE は失敗時に同梱プレビューも試す | 取得済みフレームを再利用。必要なら再生成 |
| WE の scene | 安全に解決した同梱プレビューの静止フレームを優先。なければ表示範囲に入った時に撮影 | シーンの実際の描画を優先し、失敗時に同梱プレビューを使う |

動画・シーンの変換は同時に1件とし、リクエストをまとめて `skwd-paper-v2 capture-scenes` に改行区切りの JSON で渡す。入出力とも絶対パスを使う。応答の `source` が一致し、`error` が null で、出力画像をデコードできた時だけ採用する。タイムアウトやワーカー終了時は該当項目を失敗扱いにし、後続を新しいプロセスで続ける。

キャッシュは `$XDG_CACHE_HOME/mikahayahi/wallpapers/` 以下に置く。実体パス、サイズ、更新時刻、出力仕様の版をキーに含める。WE ではプロジェクト定義、プレビュー、本体、解決した依存先の変更も検出する。生成後に再確認してから一時ファイルをリネームする。同じキーの要求はまとめ、失敗した項目は短時間の自動再試行を抑える。キャッシュ欠落時のカードはプレースホルダーを表示する。

## Kamimusubi との境界

Kamimusubi は起動時に `mikahayahi wallpaper --help` で対応状況を確認する。対応版では一覧を先に表示し、生成が完了したカードから順に更新する。旧版や CLI 未導入時は従来の [Python スキャナ](https://github.com/ry2x/Kamimusubi/blob/main/scripts/wallpaper-scan.py) で静止画を扱う。

1. [WallpaperService.qml](https://github.com/ry2x/Kamimusubi/blob/main/services/WallpaperService.qml) が `wallpaper list --json` を呼ぶ。各行は次のように、選択用 ID、再生元、画像を別のフィールドで持つ。ID は常に文字列とする。

   ```json
   {
     "id": "workshop:1234567890",
     "title": "Lake",
     "kind": "we",
     "projectType": "scene",
     "source": "/data/mikahayahi/wallpapers/workshop/1234567890",
     "thumbnail": null,
     "poster": null
   }
   ```

2. ローカルの ID は正規化した絶対パス、Workshop は `workshop:ID` とする。選択画面は表示範囲の ID をまとめて `wallpaper thumbs --stdin --jsonl` に渡す。入力は1行1個の JSON 文字列、出力は1行1件の `{id, thumbnail, poster, error}`。古いフォルダや前の再読込の応答は破棄し、選択位置は ID で維持する。大きなプレビューにも動画やディレクトリを直接渡さない。
3. `wallpaper set` に成功してから適用マークを移す。連続操作は既存の「最後の選択を優先」を維持する。ランチャーは代表画像、選択中の判定は再生元を参照する。旧 CLI との組み合わせでは現行の画像専用経路を使う。

## 適用・復元と互換性

現在の [theme.go](../lib/mikahayahi-cli/internal/theme/theme.go) は1本のパスを Matugen・保存・フックに使い、[display.go](../lib/mikahayahi-cli/internal/theme/display.go) は描画コマンドの失敗を無視する。動画を選んだ時に配色だけが変わる事故を防ぐため、適用処理を次の順にする。

1. 代表画像を準備する。動画・WE では現在分をキャッシュ外の状態ディレクトリに保存し、次の適用が成功するまで旧画像を残す。代表画像を作れなければ現在の表示を保持して理由を返す。
2. 既存のテーマロック下で対象を再検証し、`skwd-paper-v2 apply '*' SOURCE --kind KIND --replace-all` に再生元を渡す。WE はプロジェクトディレクトリ、動画はファイルを渡す。動く壁紙は初期ミュート、初版の Drawing は静止画間だけに限定する。描画失敗時に新しい選択を保存しない。
3. Matugen に代表画像を渡し、成功後に選択を確定する。配色に失敗した場合は直前の表示と配色を再適用し、復旧失敗も報告する。新しい選択の正本は `$XDG_STATE_HOME/mikahayahi/wallpaper/current.json` とし、ID・種類・再生元・代表画像を保存する。既存の `theme/current-wallpaper`、`~/.local/share/bg`、`THEME_WALLPAPER` は静止画を指す。これで[ロック画面](https://github.com/ry2x/Kamimusubi/blob/main/modules/lock/LockScreen.qml)と[ランチャー用フック](../base/.config/mikahayahi/theme-hooks.d/10-kamimusubi-launcher-bg.sh)を維持できる。
4. `theme refresh` は代表画像から配色を再生成してフックを実行し、再生には触れない。`theme restore` は新状態を優先し、なければ従来のファイルとリンクを読む。ログイン時はトランジションを省き、描画に失敗しても保存済み画像で配色とフックを復元する。再生元が一時的に読めない場合は保存した静止画を表示し、元の選択は残す。再生には Skwd が必要で、`awww` では静止画だけを表示する。

既存の `theme set`・`mikahayahi-theme set` も共通処理を使う。初回起動と従来の `theme random`・自動切替は当面画像のみとし、動画を含める場合は明示的な `wallpaper random --kind all` を用意する。ゲームモードの [IPC](https://github.com/ry2x/Kamimusubi/blob/main/core/Ipc.qml) は現在、自動切替を止める。再生の一時停止は別に管理し、ゲーム開始前から停止中の動画を勝手に再開しない。

## 実装順と確認項目

1. **共通の一覧と追加**。Go の `internal/wallpaper` に走査・分類・ID 解決を集約する。既存の画像一覧、リンク循環、重複、同名衝突、WE 内部素材の除外をテストする。
2. **代表画像と再生**。一時ディレクトリで MP4・WE video・scene と破損データを検証する。キャッシュを消した後の復元、描画失敗、Matugen 失敗、旧状態からの移行を [CLI テスト](../tests/test_cli.py) に追加する。
3. **SteamCMD 取得**。スタブで URL と ID の同一性、引数、認証切れ、途中終了、更新失敗時の旧版保持を確認する。所有アカウントで実際の取得先と購読状態が変化しないことを別途確認する。
4. **Kamimusubi 接続**。初回一覧前にデコードが走らないこと、表示範囲だけを変換すること、連続選択・フォルダ切替で古い応答を採用しないことを確認する。

### 参考にした実装と検証範囲

- [Skwd Wall](https://github.com/liixini/skwd-wall) の管理処理は Skwd Deck に分かれている。[全件・差分走査](https://github.com/liixini/skwd-deck/blob/2f7ea97a6e3a9c3802696fa94313740da16c5303/crates/skwd-wall-scan/src/scan_jobs.rs)と [WE のプレビュー選択](https://github.com/liixini/skwd-deck/blob/2f7ea97a6e3a9c3802696fa94313740da16c5303/crates/skwd-wall-core/src/infrastructure/scan/scanner/wallpaper_engine.rs)を参考にした。初版の差分処理は明示的な追加と表示範囲の要求から始める。
- [URL の解釈](https://github.com/liixini/skwd-deck/blob/2f7ea97a6e3a9c3802696fa94313740da16c5303/crates/wall-proto/src/workshop.rs)と [SteamCMD の引数](https://github.com/liixini/skwd-deck/blob/2f7ea97a6e3a9c3802696fa94313740da16c5303/crates/skwd-walld/src/infrastructure/steam.rs#L622-L637)を参照した。[Steam クライアント経由の取得](https://github.com/liixini/skwd-deck/blob/2f7ea97a6e3a9c3802696fa94313740da16c5303/crates/skwd-steam/src/download.rs)は購読を伴うため採用しない。
- [Skwd Paper のキャプチャ処理](https://github.com/liixini/skwd-paper/blob/ab6d71d6abaeb0f519003c11ff968c9dc296ed11/crates/paper-vk/src/app/scene/thumbnail.rs)を確認した。beta.29 で合成 MP4、同じ動画を含む WE プロジェクト、上流のテスト用 scene から 1280×720 PNG を取得できた。存在しない入力では終了コード 0 でも JSON にエラーが入った。実際のデスクトップへの適用・再ログイン・Workshop 取得は未検証。
