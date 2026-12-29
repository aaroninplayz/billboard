# Syncs academic/planning documents to the orphan `documents` branch without altering the local checkout.
param(
    [string]$Message = "docs: sync updated proposal, papers, and design docs"
)

$ErrorActionPreference = "Stop"
$repoRoot = (git rev-parse --show-toplevel).Trim()
$wt = Join-Path $env:TEMP "billboard-docs-sync"
if (Test-Path $wt) { Remove-Item -Recurse -Force $wt }

git worktree add $wt documents
try {
    $files = @(
        "The_Billboard_Proposal.pptx",
        "The_Billboard_Research_Paper.docx",
        "The_Billboard_Research_Paper.pdf",
        "PROPOSAL.md",
        "DESIGN.md",
        "DESIGN_PROMPTS.md",
        "SLIDES_BLUEPRINT.md"
    )
    foreach ($f in $files) {
        $src = Join-Path $repoRoot $f
        if (Test-Path $src) { Copy-Item $src $wt -Force }
    }
    $refsSrc = Join-Path $repoRoot "design_refs"
    if (Test-Path $refsSrc) {
        $refsDst = Join-Path $wt "design_refs"
        if (Test-Path $refsDst) { Remove-Item -Recurse -Force $refsDst }
        Copy-Item -Recurse $refsSrc $refsDst
    }
    Push-Location $wt
    git add -A
    $changes = git status --porcelain
    if ($changes) {
        git commit -m $Message
        git push origin documents
    } else {
        Write-Host "documents branch is already up to date."
    }
    Pop-Location
} finally {
    git worktree remove --force $wt
}
