$ErrorActionPreference = 'Stop'
$project = 'littlebird_t035'
$compose = Join-Path (Resolve-Path '.') 'src/database/compose.yaml'
$existing = @(docker ps -a --filter "label=com.docker.compose.project=$project" --format '{{.ID}}')
if ($LASTEXITCODE -ne 0 -or $existing.Count -ne 0) { throw 'T035 dedicated Compose project already exists or Docker is unavailable' }

$bytes = New-Object byte[] 24
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($bytes)
$rng.Dispose()
$password = ([BitConverter]::ToString($bytes) -replace '-', '').ToLowerInvariant()
$env:FG04_DB_USER = 'littlebird_t035'
$env:FG04_DB_PASSWORD = $password
$env:FG04_DB_NAME = 'littlebird_local_test'
$env:FG04_DB_PORT = '55432'
Remove-Item Env:DATABASE_URL -ErrorAction SilentlyContinue
Remove-Item Env:FG04_DATABASE_URL -ErrorAction SilentlyContinue
Remove-Item Env:TEST_DATABASE_URL -ErrorAction SilentlyContinue

try {
    docker compose -f $compose -p $project up -d --wait
    if ($LASTEXITCODE -ne 0) { throw 'T035 PostgreSQL container did not become healthy' }
    $container = (docker compose -f $compose -p $project ps -q fg04-db).Trim()
    if ($LASTEXITCODE -ne 0 -or $container -eq '') { throw 'T035 container identity unavailable' }
    $port = (docker port $container 5432/tcp).Trim()
    if ($port -ne '127.0.0.1:55432') { throw 'T035 database is not bound only to the expected loopback port' }
    $receipt = (docker exec $container psql -X -v ON_ERROR_STOP=1 -U $env:FG04_DB_USER -d $env:FG04_DB_NAME -Atc "SELECT current_database(), current_user, current_setting('server_version_num'), current_schema(), to_regclass('public.schema_migrations') IS NULL, (SELECT count(*) FROM pg_tables WHERE schemaname='public')").Trim()
    if ($LASTEXITCODE -ne 0) { throw 'T035 read-only identity query failed' }
    $parts = $receipt -split '\|'
    if ($parts.Count -ne 6 -or $parts[0] -ne 'littlebird_local_test' -or $parts[1] -ne 'littlebird_t035' -or -not $parts[2].StartsWith('18') -or $parts[3] -ne 'public' -or $parts[4] -ne 't' -or $parts[5] -ne '0') {
        throw 'T035 target identity or empty catalog differs from the authorized local baseline'
    }
    Write-Output "T035 read-only receipt: database=$($parts[0]); role=$($parts[1]); PostgreSQL=$($parts[2]); schema=$($parts[3]); empty catalog=true; binding=$port"
    $env:TEST_DATABASE_URL = "postgres://$($env:FG04_DB_USER):$password@127.0.0.1:55432/$($env:FG04_DB_NAME)?sslmode=disable"
    $env:GOCACHE = Join-Path (Resolve-Path 'src') '.go-cache-repair'
    Push-Location src
    try {
        go test -count=1 ./database ./server/modules/content ./server/modules/lessons/persistence/postgres ./server/modules/lessons/attempts ./server/modules/lessons/delivery ./server/modules/auth ./server/cmd/api ./server/cmd/importexam
        if ($LASTEXITCODE -ne 0) { throw 'T035 SQL integration suite failed' }
    } finally { Pop-Location }
} finally {
    Remove-Item Env:TEST_DATABASE_URL -ErrorAction SilentlyContinue
    Remove-Item Env:DATABASE_URL -ErrorAction SilentlyContinue
    Remove-Item Env:FG04_DATABASE_URL -ErrorAction SilentlyContinue
    docker compose -f $compose -p $project down -v --remove-orphans | Out-Null
    Remove-Item Env:FG04_DB_PASSWORD -ErrorAction SilentlyContinue
    $password = $null
}
