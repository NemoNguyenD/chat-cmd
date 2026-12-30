<#
day-len-github.ps1 - đẩy mã nguồn lên repo CÔNG KHAI chat-cmd. GitHub tự kiểm thử trên Windows, Mac rồi đăng file tải về.
Chạy:  powershell -ExecutionPolicy Bypass -File day-len-github.ps1
       ... -PhienBan 1.0.1     phát hành bản mới (mặc định: số trong phien-ban.txt)
       ... -DryRun             chỉ xem sẽ đẩy những gì
       ... -RemoteUrl <url>    repo khác
Cần: Git, và repo trống tên chat-cmd đã tạo ở https://github.com/new (chọn Public).
Mã thoát: 0 xong, 1 lỗi.
#>
param([string]$PhienBan = '', [string]$RemoteUrl = '', [switch]$DryRun, [switch]$KhongCho)
$ErrorActionPreference = 'Continue' # git ghi tiến trình ra stderr
$macDinh = 'https://NemoNguyenD@github.com/NemoNguyenD/chat-cmd.git'
function Dung($s) { Write-Host "DỪNG: $s" -ForegroundColor Yellow; exit 1 }

if (-not (Get-Command git -ErrorAction SilentlyContinue)) { Dung 'chưa có Git. Tải ở https://git-scm.com' }
Set-Location $PSScriptRoot
$fileBan = Join-Path $PSScriptRoot 'phien-ban.txt'
if (-not $PhienBan) { $PhienBan = (Get-Content -LiteralPath $fileBan -Raw).Trim() }
if ($PhienBan -notmatch '^\d+\.\d+\.\d+$') { Dung "phiên bản '$PhienBan' phải có dạng 1.0.0" }
$diaChi = ([string](Get-Content -LiteralPath (Join-Path 'may-khach' 'dia-chi.txt') -Raw)).Trim()
if ($diaChi -notmatch '^wss://[a-z0-9.-]+$') { Dung 'chưa có địa chỉ server. Chạy dua-server-len.ps1 trước.' }

if (-not (Test-Path '.git')) {
  git init -q; git symbolic-ref HEAD refs/heads/main
  git remote add origin $(if ($RemoteUrl) { $RemoteUrl } else { $macDinh })
} elseif ($RemoteUrl) { git remote set-url origin $RemoteUrl }
$url = git remote get-url origin
# Email ẩn của GitHub, chỉ dùng cho repo này
git config --local user.name 'NemoNguyenD'; git config --local user.email '227197507+NemoNguyenD@users.noreply.github.com'

$tag = "v$PhienBan"
$coTag = git ls-remote --tags origin "refs/tags/$tag" 2>$null
$coRepo = $LASTEXITCODE -eq 0
if ($coRepo) {
  git fetch -q origin main 2>$null
  if ($LASTEXITCODE -eq 0) {
    git rev-parse -q --verify HEAD 2>$null | Out-Null
    if ($LASTEXITCODE -ne 0) { git reset -q origin/main } # máy mới: nối tiếp lịch sử trên GitHub, giữ nguyên file ở đây
  }
}

if (-not $DryRun) { [IO.File]::WriteAllText($fileBan, "$PhienBan`n") }
git add -A 2>$null
$file = @(git diff --cached --name-only)
Write-Host "Server:    $diaChi"; Write-Host "Phiên bản: $PhienBan"; Write-Host "Đẩy tới:   $url (công khai)"; Write-Host "$($file.Count) file thay đổi:"
$file | Select-Object -First 60 | ForEach-Object { Write-Host "  $_" }
$la = @(git ls-files | Where-Object { $_ -match '(^|/)(\.dev\.vars|\.env|node_modules|\.wrangler)(/|$)|\.(exe|pem|key)$' })
if ($la.Count) { git reset -q 2>$null; Dung "có file không nên công khai: $($la -join ', ')" }
if ($DryRun) { git reset -q 2>$null; Write-Host 'DryRun: chưa ghi, chưa đẩy gì.'; exit 0 }
if (-not $coRepo) { git reset -q 2>$null; Dung 'không mở được repo. Tạo repo trống tên chat-cmd ở https://github.com/new (chọn Public, không tích thêm gì) rồi chạy lại.' }
if ($coTag) { git reset -q 2>$null; Dung "số $tag đã dùng rồi. Chạy lại với số lớn hơn, ví dụ: -PhienBan 1.0.2" }

if ($file.Count) { git commit -q -m "chat $PhienBan"; if ($LASTEXITCODE -ne 0) { Dung 'không ghi được commit, dán kết quả này cho AI.' } }
elseif (git ls-remote origin refs/heads/main 2>$null | Select-String -SimpleMatch (git rev-parse HEAD)) { Dung "không có gì mới để đẩy. Nếu lần trước GitHub báo lỗi do mạng, vào trang Actions bấm Re-run failed jobs." }
# GitHub tự tạo tag khi mọi bài thử đạt; hỏng thì sửa rồi đẩy lại cùng số cũng được
git push origin HEAD:main
if ($LASTEXITCODE -ne 0) { Dung 'đẩy lên không được (đăng nhập, mạng, hoặc GitHub có thay đổi khác). Commit vẫn còn ở máy này; dán kết quả cho AI.' }

$slug = ($url -replace '^.*github\.com[/:]', '') -replace '\.git$', ''
$trang = "https://github.com/$slug"
Write-Host "Đã đẩy. GitHub đang kiểm thử và dựng file, xem tiến trình: $trang/actions"
if ($KhongCho) { exit 0 }
$sha = git rev-parse HEAD
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
for ($i = 0; $i -lt 40; $i++) {
  Start-Sleep -Seconds 30
  try {
    $r = Invoke-RestMethod "https://api.github.com/repos/$slug/releases/tags/$tag" -TimeoutSec 20
    if ($r -and @($r.assets).Count -ge 6) { Write-Host "XONG. Bản $PhienBan đã có ở $trang/releases/latest" -ForegroundColor Green; exit 0 }
  } catch { } # 404 = chưa xong
  try {
    $chay = @((Invoke-RestMethod "https://api.github.com/repos/$slug/actions/runs?head_sha=$sha" -TimeoutSec 20).workflow_runs)
    $hong = @($chay | Where-Object { $_.status -eq 'completed' -and $_.conclusion -ne 'success' })[0]
    if ($hong) { Dung "bài thử trên GitHub bị hỏng nên CHƯA phát hành. Mở $($hong.html_url) , chép mục Annotations gửi cho AI." }
  } catch { } # GitHub giới hạn số lần hỏi, lần sau hỏi lại
}
Dung "sau 20 phút vẫn chưa thấy bản phát hành. Mở $trang/actions, bấm vào dòng màu đỏ và gửi nội dung lỗi cho AI."
