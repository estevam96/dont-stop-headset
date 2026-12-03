# DontStopHeadset

[![CI](https://github.com/estevam96/dont-stop-headset/actions/workflows/ci.yml/badge.svg)](https://github.com/estevam96/dont-stop-headset/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/estevam96/dont-stop-headset)](https://github.com/estevam96/dont-stop-headset/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/estevam96/dont-stop-headset)](go.mod)

Aplicativo multiplataforma (macOS, Windows e Linux) que roda na **bandeja do sistema** (*System Tray*) e evita que headsets sem fio com desligamento automático por inatividade — como o **Redragon Zeus Pro (H510-PRO)** — desliguem sozinhos após ~10 minutos sem áudio.

## Download e Instalação Rápida

Baixe a versão pronta para o seu sistema operacional na página de **[Releases](https://github.com/estevam96/dont-stop-headset/releases/latest)**:

| Sistema | Arquivos disponíveis | Observações |
| :--- | :--- | :--- |
| **macOS (Universal: Apple Silicon & Intel)** | `DontStopHeadset-*-macos-universal.dmg`<br>`DontStopHeadset-*-macos-universal.zip` / `.tar.gz` | Arraste `DontStopHeadset.app` para `/Applications`. Na primeira abertura, use botão direito -> **Abrir** (sem assinatura Apple paga). |
| **Windows (amd64)** | `DontStopHeadset-*-windows-amd64-setup.exe`<br>`DontStopHeadset-*-windows-amd64.zip` / `.tar.gz` | Use o instalador (`-setup.exe`) ou extraia o executável portátil (`DontStopHeadset.exe`). |
| **Linux (`amd64` e `arm64`)** | `dont-stop-headset_*_{amd64,arm64}.deb`<br>`DontStopHeadset-*-linux-{amd64,arm64}.AppImage`<br>`dont-stop-headset-*-linux-{amd64,arm64}.zip` / `.tar.gz` | `.deb` para Debian/Ubuntu (`sudo apt install ./arquivo.deb`); `.AppImage` portátil para qualquer distro (`chmod +x` e executar). |

## Como funciona

- Emite periodicamente (padrão: a cada **4 minutos**) um pulso curto (`300 ms`) em amplitude ultrabaixa (`-65 dBFS`, senoide de `30 Hz`) com envelope suave (*fade-in/fade-out* Hann de `30 ms`) para evitar estalos (*clicks/pops*).
- Diferente de tons ultrassônicos (`>19 kHz`), que costumam ser cortados pelos filtros do DAC/dongle antes de chegar ao fone, o sinal em `30 Hz` atravessa o pipeline de áudio normalmente, mas fica abaixo do limiar audível em volume normal.
- Por padrão, detecta automaticamente se você já está ouvindo áudio (música, jogo ou call) e **pula o pulso** quando há reprodução ativa.

## Recursos do menu na bandeja

- **Manter headset ativo**: liga/pausa os pulsos com 1 clique (o ícone muda entre ativo e pausado).
- **Pausar temporariamente**: pausa por **1 hora** ou **2 horas** e retoma automaticamente após o tempo escolhido (ou clique em **Retomar agora**).
- **Dispositivo de saída**: selecione *Padrão do sistema* ou diretamente o seu headset (a lista é atualizada automaticamente a cada 20s quando você conecta/desconecta o dongle, além de possuir atualização manual).
- **Calibração e Sinal**:
  - *Disparar pulso agora (inaudível)*
  - *Testar áudio no fone (audível)* — toca um tom suave de 440 Hz para confirmar que o áudio está chegando no fone certo.
  - *Pular se houver áudio tocando* — ativado por padrão; evita pulsos desnecessários quando já existe áudio ativo no dispositivo.
  - *Horário silencioso (`23:00–08:00`)* — suspende pulsos automáticos durante o intervalo configurado em `config.json` (`quiet_start` / `quiet_end`).
  - *Modo do sinal*: `Senoide 30 Hz (padrão)`, `Ruído suave`, `Silêncio ativo`
  - *Intensidade*: `-75 dB`, `-65 dB (padrão)`, `-55 dB`, `-45 dB`
  - *Intervalo*: `2`, `4 (padrão)`, `6` ou `8` minutos
- **Idioma / Language**: detecção automática do sistema operacional ou seleção manual entre **Português (BR)** e **English** sem reiniciar o app.
- **Iniciar com o sistema**: configura inicialização automática nativa (`LaunchAgent` no macOS, Registro `Run` no Windows, XDG autostart no Linux).
- **Abrir pasta de logs**, **Verificar atualizações** (consulta o GitHub Releases) e exibição da **versão** atual.

## Build a partir do código-fonte

### macOS (`.app` + `.dmg`)

```bash
./packaging/macos/build_macos.sh
# Ou binário Universal (Apple Silicon + Intel):
UNIVERSAL=1 ./packaging/macos/build_macos.sh
```

Para instalar direto em `/Applications` (ou `~/Applications`) e abrir:

```bash
./packaging/macos/install.sh
```

### Windows (`.exe` + Instalador Inno Setup)

Requer Go + compilador C (MinGW-w64 / TDM-GCC) e opcionalmente [Inno Setup 6](https://jrsoftware.org/isinfo.php):

```powershell
.\packaging\windows\build_windows.ps1
# Gera:
#   dist\DontStopHeadset.exe (com ícone e metadados embutidos)
#   dist\DontStopHeadset-Setup-Windows.exe (se ISCC.exe estiver instalado)
```

### Linux (`.deb`, `.AppImage` ou instalação local)

Dependências de compilação/tray no Debian/Ubuntu:

```bash
sudo apt-get install -y libasound2-dev libayatana-appindicator3-dev gcc pkg-config
```

Instalação local (`~/.local`):

```bash
./packaging/linux/install.sh
```

Ou gerar pacotes `.deb` / `.AppImage`:

```bash
./packaging/linux/build_deb.sh
./packaging/linux/build_appimage.sh
```

## Calibração recomendada para o Redragon Zeus Pro (H510-PRO)

1. Conecte o dongle 2.4 GHz do Zeus Pro e abra o **DontStopHeadset** na bandeja.
2. Em **Dispositivo de saída**, selecione o headset (ou deixe em *Padrão do sistema*).
3. Clique em **Calibração e Sinal -> Testar áudio no fone (audível)** e confirme que ouve o tom suave no fone.
4. Deixe sem tocar nenhuma mídia por **12–15 minutos**:
   - Se o headset permanecer ligado e você não ouvir nada: pronto!
   - Se ele ainda desligar: aumente **Intensidade** de `-65 dB` para `-55 dB` (ou mude **Modo do sinal** para **Ruído suave**).

## Observações importantes

- **Volume em 0% ou Mute no SO:** Se o áudio do sistema/dispositivo estiver mutado, o mixer do SO zera o pulso antes de enviá-lo ao dongle.
- **Suspensão seletiva de USB (Windows):** Caso o Windows desligue a energia da porta USB do dongle 2.4 GHz em *idle*, desative *Suspensão seletiva de USB* nas Opções de Energia do Painel de Controle.
- **Logs e configuração:** Ficam salvos na pasta de configuração do usuário (`~/Library/Application Support/dont-stop-headset/` no macOS, `%AppData%\dont-stop-headset\` no Windows, `~/.config/dont-stop-headset/` no Linux) — acessível direto pelo menu **Abrir pasta de logs**.

## Licença

Distribuído sob a licença [MIT](LICENSE).
