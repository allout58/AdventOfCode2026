{ pkgs, lib, config, inputs, ... }:

{
  # https://devenv.sh/packages/
  packages = with pkgs; [
    git
  ];

  # https://devenv.sh/languages/
  languages.go.enable = true;

  scripts.check.exec = ''echo "Formating..." && go fmt ./... && echo "Vetting..." && go vet ./...'';

  # See full reference at https://devenv.sh/reference/options/
}
