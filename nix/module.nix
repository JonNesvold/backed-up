self:
{ config, lib, pkgs, ... }:
let
  cfg = config.services.backed-up;
in
{
  options.services.backed-up = {
    enable = lib.mkEnableOption "backed-up watch, which offers a phone backup by notification when the phone is plugged in";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
      description = "The backed-up package.";
    };

    dir = lib.mkOption {
      type = lib.types.str;
      default = "%h/backed-up/backup";
      description = "Where spec.json and APKs are written. %h is the user's home directory (systemd specifier).";
    };
  };

  config = lib.mkIf cfg.enable {
    environment.systemPackages = [ cfg.package pkgs.android-tools ];

    systemd.user.services.backed-up-watch = {
      description = "backed-up - offer a phone backup when it is plugged in";
      wantedBy = [ "graphical-session.target" ];
      partOf = [ "graphical-session.target" ];
      after = [ "graphical-session.target" ];

      serviceConfig = {
        Type = "simple";
        ExecStart = "${cfg.package}/bin/backed-up watch";
        Restart = "no";
        Environment = [
          "BACKED_UP_ADB=${pkgs.android-tools}/bin/adb"
          "BACKED_UP_NOTIFY=${pkgs.libnotify}/bin/notify-send"
          "BACKED_UP_DIR=${cfg.dir}"
        ];
      };
    };
  };
}
