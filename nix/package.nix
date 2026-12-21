{ lib, buildGoModule }:
buildGoModule {
  pname = "backed-up";
  version = "0.1.0";
  src = lib.cleanSource ../.;
  # First `nix build` fails and prints the real hash; put it here.
  vendorHash = "sha256-BI+ANtlONARj5ZHVpcHf6XwbAE/btjpm/MeMxoEgE74=";
  subPackages = [ "cmd/backed-up" ];
  meta = {
    description = "Capture and apply a GrapheneOS phone's apps, permissions and settings over adb";
    homepage = "https://github.com/JonNesvold/backed-up";
    mainProgram = "backed-up";
    platforms = lib.platforms.unix;
  };
}
