<#
dua-server-len.ps1 - đưa server chat lên tài khoản Cloudflare của bạn, rồi ghi địa chỉ vào may-khach\dia-chi.txt.
Chạy:  powershell -ExecutionPolicy Bypass -File dua-server-len.ps1
       ... -DryRun     chỉ đóng gói thử, không đưa lên
Cần: Node.js 22.19 trở lên. Lần đầu sẽ mở trình duyệt để bạn đăng nhập Cloudflare và bấm Allow.
Chạy lại bất cứ lúc nào để cập nhật server; địa chỉ không đổi. Mã thoát: 0 xong, 1 lỗi.
#>
param([switch]$DryRun)
$ErrorActionPreference = 'Continue' # npm, wrangler ghi tiến trình ra stderr
$chu = Join-Path $PSScriptRoot 'may-chu'; $fileDiaChi = Join-Path (Join-Path $PSScriptRoot 'may-khach') 'dia-chi.txt'
function Dung($s) { Write-Host "DỪNG: $s" -ForegroundColor Yellow; exit 1 }

if (-not (Get-Command node -ErrorAction SilentlyContinue)) { Dung 'chưa có Node.js. Tải bản LTS ở https://nodejs.org, cài xong mở lại cửa sổ này.' }
$ver = (node --version) -replace '^v', ''
if ([version]$ver -lt [version]'22.19.0') { Dung "Node.js đang là $ver, cần 22.19 trở lên: https://nodejs.org" }

Push-Location $chu
$ra = Join-Path ([IO.Path]::GetTempPath()) "chat-cmd-deploy-$PID.jsonl"
$env:WRANGLER_SEND_METRICS = 'false'; $env:WRANGLER_HIDE_BANNER = 'true'
try {
  if (-not (Test-Path 'node_modules/wrangler')) {
    Write-Host 'Đang tải công cụ của Cloudflare (chỉ lần đầu)...'
    npm ci --no-audit --no-fund
    if ($LASTEXITCODE -ne 0) { Dung 'npm ci bị lỗi, dán toàn bộ kết quả này cho AI.' }
  }
  if ($DryRun) { npx --no-install wrangler deploy --dry-run; if ($LASTEXITCODE -ne 0) { Dung 'đóng gói thử bị lỗi.' }; Write-Host 'DryRun: chưa đưa gì lên.'; exit 0 }

  npx --no-install wrangler whoami --json 2>$null | Out-Null # có --json mới trả mã lỗi khi chưa đăng nhập
  if ($LASTEXITCODE -ne 0) { npx --no-install wrangler login; if ($LASTEXITCODE -ne 0) { Dung 'chưa đăng nhập được Cloudflare.' } }
  $env:WRANGLER_OUTPUT_FILE_PATH = $ra
  npx --no-install wrangler deploy
  if ($LASTEXITCODE -ne 0) { Dung 'đưa lên không được, dán toàn bộ kết quả này cho AI.' }

  $url = ''
  if (Test-Path -LiteralPath $ra) {
    foreach ($d in Get-Content -LiteralPath $ra -Encoding UTF8) {
      $j = $d | ConvertFrom-Json
      if ($j.type -eq 'deploy') { $url = @($j.targets | Where-Object { $_ -match '\.workers\.dev' })[0] }
    }
  }
  if ($url -notmatch '^(https://)?([a-z0-9.-]+\.workers\.dev)/?$') { Dung 'server đã lên nhưng không đọc được địa chỉ. Dán toàn bộ kết quả này cho AI.' }
  $may = $Matches[2]
} finally {
  Remove-Item Env:WRANGLER_OUTPUT_FILE_PATH -ErrorAction SilentlyContinue
  Remove-Item -LiteralPath $ra -ErrorAction SilentlyContinue
  Pop-Location
}

# Địa chỉ mới có thể cần vài phút mới chạy
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
Write-Host "Đang chờ https://$may trả lời..."
$ok = $false
for ($i = 0; $i -lt 30 -and -not $ok; $i++) {
  try { $ok = ([string](Invoke-WebRequest "https://$may/" -UseBasicParsing -TimeoutSec 10).Content).Trim() -eq 'chat-cmd' } catch { }
  if (-not $ok) { Start-Sleep -Seconds 6 }
}
[IO.File]::WriteAllText($fileDiaChi, "wss://$may`n")
Write-Host "Đã ghi wss://$may vào may-khach\dia-chi.txt"
if (-not $ok) { Dung 'server đã lên nhưng máy này chưa truy cập được sau 3 phút. Thử mở địa chỉ https ở trên bằng trình duyệt; mạng công ty có thể đang chặn.' }
Write-Host 'XONG. Server đang chạy. Bước tiếp theo: day-len-github.ps1' -ForegroundColor Green
exit 0
