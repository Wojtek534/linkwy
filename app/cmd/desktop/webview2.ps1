$ErrorActionPreference = 'Stop'
$runtime = Join-Path $PSScriptRoot 'MicrosoftEdgeWebview2Setup.exe'
try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    Invoke-WebRequest -UseBasicParsing -TimeoutSec 120 -Uri 'https://go.microsoft.com/fwlink/p/?LinkId=2124703' -OutFile $runtime
    $signature = Get-AuthenticodeSignature -LiteralPath $runtime
    if ($signature.Status -ne 'Valid' -or
        $signature.SignerCertificate.GetNameInfo([System.Security.Cryptography.X509Certificates.X509NameType]::SimpleName, $false) -ne 'Microsoft Corporation') {
        throw 'Microsoft runtime signature verification failed.'
    }
    $process = Start-Process -FilePath $runtime -ArgumentList '/silent','/install' -PassThru -Wait
    exit $process.ExitCode
} catch {
    Write-Error $_
    exit 1
}
