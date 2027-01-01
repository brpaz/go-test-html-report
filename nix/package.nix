{
  lib,
  buildGoModule,
  version,
}:

buildGoModule {
  pname = "go-test-html-report";
  inherit version;

  # Only Go sources, so that other changes do not trigger a rebuild.
  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../go.mod
      ../go.sum
      ../cmd
      ../internal
    ];
  };

  vendorHash = "sha256-u687oTunnBGlzK0WlXOHdfLsbqv/fYVrp0UyjDt95JA=";
  ldflags = [
    "-s"
    "-w"
    "-X main.version=${version}"
  ];

  meta = {
    description = "CLI that generates HTML reports from go test results";
    homepage = "https://github.com/brpaz/go-test-html-report";
    license = lib.licenses.mit;
    mainProgram = "go-test-html-report";
  };
}
