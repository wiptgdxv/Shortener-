param(
  [string]$LogPath = "C:\nginx\logs\shortener-access.log",
  [string]$Output = "C:\nginx\html\goaccess.html",
  [int]$Port = 7890
)

# 需要提前安装 goaccess 并加入 PATH
# choco install goaccess -y

goaccess $LogPath `
  --real-time-html `
  --ws-url=ws://127.0.0.1:$Port `
  --port=$Port `
  --log-format='%h %^[%d:%t %^] "%r" %s %b "%R" "%u" "%v"' `
  --date-format=%d/%b/%Y `
  --time-format=%H:%M:%S `
  --output=$Output
