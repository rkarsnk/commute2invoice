# commute2invoice(交通費精算Webアプリ)をpodmanコンテナとしてデプロイするNixOSモジュール。
# flake.nix から commute2invoiceSrc(このリポジトリの Dockerfile・go.mod・go.sum・src/ だけを
# 含むストアパス)を受け取って使う。NixOS-Server-config の
# hosts/nixserv/container/commute2invoice.nix をこのリポジトリへ移したもので、定義の内容は同等。
# importした時点で有効になる(enableオプションはない)。
#
# 公開イメージが存在せず、Dockerfileはapt-get/go mod downloadでネットワーク取得するため
# Nixのビルドサンドボックス内(pkgs.dockerTools等)では実行できない。よってsystemdの
# oneshotサービス(commute2invoice-build-image)で通常の `podman build` を実行し、
# ローカルにイメージを作る。ビルドコンテキストは commute2invoiceSrc(ストアパス)なので、
# Dockerfile・go.mod・go.sum・src/ を変えた版のflakeを取り込んで nixos-rebuild switch すると、
# ユニットの内容が変わり commute2invoice-build-image と podman-commute2invoice が再起動される。
# 手動で再ビルドする場合:
#   sudo systemctl restart commute2invoice-build-image.service
#   sudo systemctl restart podman-commute2invoice.service
#
# DBファイル(SQLite)は dataDir(既定: RAID1の/srvdata配下)に永続化する。
#
# commute2invoice自体はデバイスアクセス等の特権を必要としないアプリ
# (Go+SQLite+PDF生成・交通会社明細書PDFの結合)なので、rootful podmanで動かす理由がない。
# PDF結合に必要なpdfunite (poppler-utils) は、Dockerfileでイメージに含める。
# 専用の非rootシステムユーザーを作り、rootless podmanで動かす。
# rootless podmanはイメージストアがユーザーごとに独立するため、ビルドサービスも
# 同じユーザーで実行する必要がある(rootでbuildしてもrootlessコンテナからは見えない)。

{ commute2invoiceSrc }:

{ config, lib, ... }:

let
  cfg = config.services.commute2invoice;
  runUser = cfg.user;
  imageName = "commute2invoice:local";
in
{
  options.services.commute2invoice = {
    port = lib.mkOption {
      type = lib.types.port;
      default = 8080;
      description = "ホスト側で公開するポート(コンテナ内は8080固定)。";
    };
    dataDir = lib.mkOption {
      type = lib.types.str;
      default = "/srvdata/commute2invoice";
      description = "SQLite DB等を永続化するホスト側ディレクトリ(コンテナ内/data)。";
    };
    user = lib.mkOption {
      type = lib.types.str;
      default = "commute2invoice";
      description = "rootless podmanでイメージのビルドとコンテナ実行を行う専用システムユーザー名。";
    };
  };

  config = {
    users.groups.${runUser} = { };
    users.users.${runUser} = {
      isSystemUser = true;
      group = runUser;
      uid = 400;
      # isSystemUser=trueだとデフォルトでhomeが/var/empty(書き込み不可)になり、
      # rootless podmanのストレージ($HOME/.local/share/containers)を置けない。
      home = "/var/lib/${runUser}";
      createHome = true;
      # lingerがないとログインセッションなしにuser@<uid>.service(rootless podmanが依存する
      # systemdユーザーマネージャ)が起動せず、コンテナがブート時に自動起動しない。
      linger = true;
      # rootless podmanのユーザー名前空間マッピングに必要なsubuid/subgidを自動割り当てする
      # (isSystemUser=trueの場合はデフォルトで割り当てられないため明示的に有効化)。
      autoSubUidGidRange = true;
    };

    systemd.tmpfiles.rules = [
      # 既存データ(以前rootfulで動かしていた際にroot所有で作られたDBファイル含む)も
      # 所有者を書き換えるため再帰的な Z を使う。
      "Z ${cfg.dataDir} 0755 ${runUser} ${runUser} -"
    ];

    systemd.services.commute2invoice-build-image = {
      description = "commute2invoice のpodmanイメージをソースからビルドする(${runUser}ユーザーのrootless podman)";
      wants = [ "network-online.target" ];
      after = [ "network-online.target" ];
      environment.HOME = config.users.users.${runUser}.home;
      serviceConfig = {
        Type = "oneshot";
        RemainAfterExit = true;
        User = runUser;
        # podman build中のRUNステップ(apt-get等)がcrunでコンテナを作る際、systemdの
        # cgroupドライバー経由でtransient scopeの作成をsd-bus越しに要求する。
        # このサービス自体にcgroup委譲(Delegate)がないと"sd-bus call: Permission denied"で
        # 失敗する。oci-containersが生成するpodman-commute2invoice.serviceには
        # モジュールが自動でDelegate=trueを付けているが、このoneshotサービスは
        # 手書きのため明示的に必要。
        Delegate = true;
        ExecStart = "${config.virtualisation.podman.package}/bin/podman build -f ${commute2invoiceSrc}/Dockerfile -t ${imageName} ${commute2invoiceSrc}";
      };
    };

    # oci-containersが生成するpodman-commute2invoice.serviceより先にイメージビルドを終わらせる。
    systemd.services."podman-commute2invoice" = {
      after = [ "commute2invoice-build-image.service" ];
      requires = [ "commute2invoice-build-image.service" ];
    };

    virtualisation.oci-containers.containers.commute2invoice = {
      image = imageName;
      autoStart = true;
      podman.user = runUser;
      ports = [ "${toString cfg.port}:8080" ];
      volumes = [ "${cfg.dataDir}:/data" ];
      environment = {
        GIN_MODE = "release";
        PORT = "8080";
        SERVER_HOST = "0.0.0.0";
        DB_PATH = "/data/commute2invoice.db";
        LOG_LEVEL = "info";
        TZ = "Asia/Tokyo";
      };
    };
  };
}
