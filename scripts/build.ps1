Param(
    [Parameter(Mandatory = $false, HelpMessage = "The OS to build for")]
    $BuildOS = "windows",
    [Parameter(Mandatory = $false, HelpMessage = "The CPU architecture to build for")]
    $BuildArch = "amd64",
    [Parameter(Mandatory = $false, HelpMessage = "The build artifact path")]
    $BuildOutput = "dist/pingo.exe",
    [Parameter(Mandatory = $false, HelpMessage = "The name of the file to build")]
    $BuildTarget = "./main.go"
)

$env:GOOS = $BuildOS
$env:GOARCH = $BuildArch

Write-Host "Building $($BuildTarget), outputting to $($BuildOutput)" -ForegroundColor Cyan
try {
    go build -o $BuildOutput $BuildTarget
    Write-Host "Build successful" -ForegroundColor Green
    exit(0)
}
catch {
    Write-Error "Error building app. Details: $($_.Exception.Message)"
    exit(1)
}
