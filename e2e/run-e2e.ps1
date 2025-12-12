# Run e2e tests (Windows PowerShell)
# From repository root
$ret = 0
try {
	docker-compose up -d --build
	Write-Host "Waiting for services to start..."
	Start-Sleep -Seconds 6
	Push-Location e2e
	if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
		Write-Error "Go not found in PATH"
		$ret = 2
	} else {
		& go test -v ./...
		$ret = $LASTEXITCODE
	}
	Pop-Location
} finally {
	docker-compose down
}
exit $ret
