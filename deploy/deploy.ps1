# Builds the images and runs the app on a local k3d cluster.
# Run it again after a code change to deploy the new version.
$cluster = 'todo'
$context = "k3d-$cluster"
$root = Split-Path $PSScriptRoot -Parent

function Assert-Ok($step) {
    if ($LASTEXITCODE -ne 0) { Write-Host "FAILED: $step" -ForegroundColor Red; exit 1 }
}

Write-Host '1. Build images'
foreach ($service in 'auth', 'todo') {
    docker build -q --build-arg SERVICE=$service -t "todo-app/${service}:local" $root
    Assert-Ok "build $service"
}

Write-Host '2. Create cluster (only the first time)'
$names = @((k3d cluster list -o json | Out-String | ConvertFrom-Json) | ForEach-Object { $_.name })
if ($names -notcontains $cluster) {
    k3d cluster create $cluster --api-port 127.0.0.1:6550 -p '127.0.0.1:8080:80@loadbalancer' --wait
    Assert-Ok 'create cluster'
}

Write-Host '3. Load images into the cluster'
k3d image import todo-app/auth:local todo-app/todo:local -c $cluster
Assert-Ok 'load images'

Write-Host '4. Create the token secret (only the first time)'
$found = kubectl --context $context get secret app-secret --ignore-not-found -o name
Assert-Ok 'read secret'
if (-not $found) {
    $secret = [guid]::NewGuid().ToString('N') + [guid]::NewGuid().ToString('N')
    kubectl --context $context create secret generic app-secret "--from-literal=jwt-secret=$secret"
    Assert-Ok 'create secret'
}

Write-Host '5. Deploy'
kubectl --context $context apply -f "$PSScriptRoot/k8s.yaml"
Assert-Ok 'apply'
kubectl --context $context rollout restart deployment/auth deployment/todo
foreach ($name in 'valkey', 'auth', 'todo') {
    kubectl --context $context rollout status "deployment/$name" --timeout=180s
    Assert-Ok "start $name"
}

Write-Host 'Ready:' -ForegroundColor Green
Write-Host '  Auth docs  http://localhost:8080/docs/auth/'
Write-Host '  Todo docs  http://localhost:8080/docs/todo/'
