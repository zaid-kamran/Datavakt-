$base = "https://datavakt.onrender.com"
$h2 = @{ "X-Organisation-Id" = "2" }
$fail = 0
foreach ($p in "ai-systems","incidents-all","security-incidents","policies","agents") {
  $r = Invoke-WebRequest "$base/api/$p" -Headers $h2 -UseBasicParsing
  $body = $r.Content.Trim()
  if ($body -eq "[]" -or $body -eq "null") {
    "PASS  $p"
  } else {
    "FAIL  $p  -> $body"
    $fail++
  }
}
if ($fail -gt 0) { exit 1 } else { "All cross-organisation checks passed." }