#!/bin/bash

# Script de instalación para orgmweb
# Descarga el binario compilado y lo instala en ~/.local/bin

set -e

BINARY_NAME="orgmweb"
INSTALL_DIR="$HOME/.local/bin"
# Descargar el binario desde el repo (no desde la misma URL de install.sh)
DOWNLOAD_URL="https://raw.githubusercontent.com/osmargm1202/orgmweb/master/orgmweb"
TEMP_DIR=$(mktemp -d)

echo "Instalando $BINARY_NAME..."

# Crear directorio de instalación si no existe
mkdir -p "$INSTALL_DIR"

# Descargar binario
echo "Descargando binario desde $DOWNLOAD_URL..."
if command -v wget &> /dev/null; then
    wget -q -O "$TEMP_DIR/$BINARY_NAME" "$DOWNLOAD_URL"
elif command -v curl &> /dev/null; then
    curl -sL -o "$TEMP_DIR/$BINARY_NAME" "$DOWNLOAD_URL"
else
    echo "Error: se requiere wget o curl para descargar el binario"
    exit 1
fi

# Verificar que se descargó correctamente
if [ ! -f "$TEMP_DIR/$BINARY_NAME" ]; then
    echo "Error: no se pudo descargar el binario"
    exit 1
fi

# Hacer ejecutable
chmod +x "$TEMP_DIR/$BINARY_NAME"

# Copiar a directorio de instalación
cp "$TEMP_DIR/$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME"

# Limpiar archivo temporal
rm -f "$TEMP_DIR/$BINARY_NAME"
rmdir "$TEMP_DIR"

echo "✓ $BINARY_NAME instalado en $INSTALL_DIR/$BINARY_NAME"

# Verificar si está en PATH
if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
    echo ""
    echo "⚠️  Advertencia: $INSTALL_DIR no está en tu PATH"
    echo "Agrega esta línea a tu ~/.bashrc, ~/.zshrc o ~/.config/fish/config.fish:"
    echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
    echo ""
    echo "Luego ejecuta: source ~/.bashrc (o el archivo correspondiente)"
else
    echo "✓ $INSTALL_DIR está en tu PATH"
fi

echo ""
echo "Instalación completada. Ejecuta '$BINARY_NAME --help' para comenzar."


