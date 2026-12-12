# commute2invoice

交通費精算Webアプリ

macOSのApple Containerを使う起動手順は、[macOS Containerでの起動](docs/macos-container.md)を参照してください。

## Docker Composeでの起動

Docker Desktopなど、Docker Composeを利用できる環境では次のコマンドで起動できます。

```sh
docker compose up --build --detach
```

ブラウザで <http://localhost:8080> を開いてください。SQLiteのデータベースは
ホストの `./data/commute2invoice.db` に保存されるため、コンテナを停止・再作成しても
保持されます。

```sh
docker compose ps
curl --fail http://localhost:8080/health
docker compose logs --follow app
docker compose down
```

データも削除する場合は、`docker compose down` の後に `./data` ディレクトリを削除してください。

## 開発時のローカル起動

Go 1.21以降に加えて、PDF生成用の`wkhtmltopdf`と明細書PDF結合用の`pdfunite`（Poppler）が必要です。両コマンドがない場合は、PDFを含む動作確認を上記のContainer環境で行ってください。

```sh
go run ./src/cmd
```

## NixOSへのデプロイ

`flake.nix` が NixOS モジュール `nixosModules.commute2invoice`(`nixosModules.default` も同じ)を提供します。
利用側の flake で input として取り込み、モジュールを import すると、専用の非rootユーザーによる
rootless podman で、このリポジトリの Dockerfile からイメージをビルドして起動します。

```nix
# flake.nix
inputs.commute2invoice.url = "github:rkarsnk/commute2invoice";
inputs.commute2invoice.inputs.nixpkgs.follows = "nixpkgs";

# configuration.nix
imports = [ inputs.commute2invoice.nixosModules.commute2invoice ];
# 必要なら上書き(既定値: port = 8080, dataDir = "/srvdata/commute2invoice", user = "commute2invoice")
# services.commute2invoice.port = 8080;
```

詳細は `nixos-module.nix` の冒頭コメントを参照してください。
