{
  description = "document - development environment";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});

      # Laravel CLI (laravel/cli-releases). Not in nixpkgs yet; nixpkgs' `laravel`
      # is the PHP installer, which doesn't scaffold Laravel Go apps.
      cliVersion = "0.5.1";
      cliArtifacts = {
        x86_64-linux = { target = "x86_64-unknown-linux-musl"; sha256 = "0d3e8e997ef012d3f4aff0f95808749e6bf354a9e58dc498fd59518e8ca799ec"; };
        aarch64-linux = { target = "aarch64-unknown-linux-gnu"; sha256 = "a5444b9d590ff6b3102a505e89ef91ccf10501f14cc35857783e92b2d045c104"; };
        x86_64-darwin = { target = "x86_64-apple-darwin"; sha256 = "11a71ddffd3d65ca3a2ae4ac4f605534ad29a00e8bd321a4f504b2ebe2bcec7e"; };
        aarch64-darwin = { target = "aarch64-apple-darwin"; sha256 = "ad5008e36b805424642f49965c1f38f38dc879469ae73b1b6772b8311915a46a"; };
      };

      laravelCli = pkgs:
        let artifact = cliArtifacts.${pkgs.stdenv.hostPlatform.system};
        in pkgs.stdenv.mkDerivation {
          pname = "laravel-cli";
          version = cliVersion;
          src = pkgs.fetchurl {
            url = "https://github.com/laravel/cli-releases/releases/download/v${cliVersion}/laravel-cli-${artifact.target}.tar.xz";
            inherit (artifact) sha256;
          };
          nativeBuildInputs = pkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux [ pkgs.autoPatchelfHook ];
          buildInputs = pkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux [ pkgs.stdenv.cc.cc.lib ];
          installPhase = ''
            install -Dm755 laravel $out/bin/laravel
          '';
        };
    in
    {
      packages = forAllSystems (pkgs: { laravel-cli = laravelCli pkgs; });

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = [
            pkgs.go_1_27
            pkgs.gopls
            pkgs.nodejs_24
            pkgs.postgresql_17 # psql client; the server runs via compose.yaml
            (laravelCli pkgs)
            # Linters that CI runs too.
            pkgs.golangci-lint
            pkgs.gitleaks
            pkgs.actionlint
            pkgs.shellcheck
          ];
          shellHook = ''
            export LARAVEL_CLI_DISABLE_UPDATE=1
          '';
        };
      });
    };
}
