#!/bin/bash

# --- Configurações do Build ---
APP_NAME="todo-app"
BUILD_DIR="./bin"
PLATFORMS=("linux/amd64" "windows/amd64" "darwin/amd64")

# Pega a versão do Git ou usa uma data de fallback
GIT_COMMIT=$(git rev-parse HEAD 2>/dev/null || echo "unknown")
BUILD_TIME=$(date +"%Y-%m-%d_%H:%M:%S")

# --- Limpeza e Criação de Diretórios ---
echo "▶️ Limpando o diretório de build..."
rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR"

# --- Loop de Compilação ---
for PLATFORM in "${PLATFORMS[@]}"
do
    GOOS=${PLATFORM%/*}
    GOARCH=${PLATFORM#*/}
    OUTPUT_NAME="$APP_NAME-$GOOS-$GOARCH"
    
    if [ "$GOOS" == "windows" ]; then
        OUTPUT_NAME+='.exe'
    fi  
    
    OUTPUT_PATH="$BUILD_DIR/$OUTPUT_NAME"

    echo "🏗️ Construindo para $GOOS/$GOARCH em $OUTPUT_PATH"
    
    # Define as flags de ldflags para injetar informações de versão
    # A variável 'main.version' precisa ser definida no seu código Go
    LDFLAGS="-s -w -X 'main.version=$GIT_COMMIT' -X 'main.buildTime=$BUILD_TIME'"
    
    env GOOS=$GOOS GOARCH=$GOARCH go build -ldflags "$LDFLAGS" -o "$OUTPUT_PATH"

    if [ $? -ne 0 ]; then
        echo "❌ Erro na compilação para $GOOS/$GOARCH. Abortando."
        exit 1
    else
        echo "✅ Compilação concluída."
    fi
done

echo "🎉 Todas as compilações foram concluídas com sucesso!"