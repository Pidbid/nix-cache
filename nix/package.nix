{
  lib,
  buildGoModule,
  go,
}:
(buildGoModule.override { inherit go; }) (finalAttrs: {
  pname = "nix-cache";
  version = "0.0.0";

  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../go.mod
      ../cmd
      ../internal
    ];
  };

  # The module has no dependency yet. With the first one: add ../go.sum to the fileset, set
  # `proxyVendor = true` and a hash here, and update it whenever go.mod or go.sum change.
  vendorHash = null;
  subPackages = [ "cmd/nix-cache" ];
  # CI's `just check` runs the tests, with -race; testing again here only slows the build.
  doCheck = false;
  env.CGO_ENABLED = "0";
  ldflags = [
    "-s"
    "-w"
    "-X main.version=${finalAttrs.version}"
  ];

  meta = {
    description = "A Nix binary cache on a plain bucket: push, public reads, stateless garbage collection";
    homepage = "https://github.com/firefly-engineering/nix-cache";
    license = lib.licenses.mit;
    mainProgram = "nix-cache";
  };
})
