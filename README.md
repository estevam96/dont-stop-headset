# DontStopHeadset

Aplicativo multiplataforma (macOS, Windows e Linux) que roda na **bandeja do sistema** (*System Tray*) e evita que headsets sem fio com desligamento automático por inatividade — como o **Redragon Zeus Pro (H510-PRO)** — desliguem sozinhos após ~10 minutos sem áudio.

## Como funciona

- Emite periodicamente (padrão: a cada **4 minutos**) um pulso curto (`300 ms`) em amplitude ultrabaixa (`-65 dBFS`, senoide de `30 Hz`) com envelope suave (*fade-in/fade-out* Hann de `30 ms`) para evitar estalos (*clicks/pops*).
- Diferente de tons ultrassônicos (`>19 kHz`), que costumam ser cortados pelos filtros do DAC/dongle antes de chegar ao fone, o sinal em `30 Hz` atravessa o pipeline de áudio normalmente, mas fica abaixo do limiar audível em volume normal.
- Permite **habilitar/desabilitar**, selecionar o **dispositivo de saída** específico (ex.: Redragon Zeus Pro), **calibrar** modo/intensidade/intervalo e ativar **Iniciar com o sistema** direto pelo ícone na bandeja.

## Recursos do menu na bandeja

- **Manter headset ativo**: liga/pausa os pulsos com 1 clique (o ícone muda entre ativo e pausado).
- **Dispositivo de saída**: selecione *Padrão do sistema* ou diretamente o seu headset (se desconectado, o app aguarda e retoma automaticamente quando reconectar).
- **Calibração e Sinal**:
  - *Disparar pulso agora (inaudível)*
  - *Testar áudio no fone (audível)* — toca um tom suave de 440 Hz para confirmar que o áudio está chegando no fone certo.
  - *Modo do sinal*: `Senoide 30 Hz (padrão)`, `Ruído suave`, `Silêncio ativo`
  - *Intensidade*: `-75 dB`, `-65 dB (padrão)`, `-55 dB`, `-45 dB`
  - *Intervalo*: `2`, `4 (padrão)`, `6` ou `8` minutos
- **Iniciar com o sistema**: configura inicialização automática nativa (`LaunchAgent` no macOS, Registro `Run` no Windows, XDG autostart no Linux).

## Instalação e Build

### macOS (`.app` + `.dmg`)

```bash
./packaging/macos/build_macos.sh
# Gera:
#   dist/DontStopHeadset.app
#   dist/DontStopHeadset-macOS.dmg
```

Para instalar direto em `/Applications` (ou `~/Applications`) e abrir:

```bash
./packaging/macos/install.sh
```

> **Dica macOS:** Como o app não possui assinatura paga da Apple Developer, na primeira abertura pode ser necessário clicar com o botão direito em `DontStopHeadset.app` -> **Abrir** (ou permitir em *Ajustes do Sistema -> Privacidade e Segurança*).

### Windows (`.exe` + Instalador Inno Setup)

Requer Go + compilador C (MinGW-w64 / TDM-GCC) e opcionalmente [Inno Setup 6](https://jrsoftware.org/isinfo.php):

```powershell
.\packaging\windows\build_windows.ps1
# Gera:
#   dist\DontStopHeadset.exe
#   dist\DontStopHeadset-Setup-Windows.exe (se ISCC.exe estiver instalado)
```

### Linux (`.deb` ou instalação local)

Dependências de compilação/tray no Debian/Ubuntu:

```bash
sudo apt-get install -y libasound2-dev libayatana-appindicator3-dev gcc pkg-config
```

Instalação local (`~/.local`):

```bash
./packaging/linux/install.sh
```

Ou gerar pacote `.deb`:

```bash
./packaging/linux/build_deb.sh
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
- **Logs e configuração:** Ficam salvos na pasta de configuração do usuário (`~/Library/Application Support/dont-stop-headset/` no macOS, `%AppData%\dont-stop-headset\` no Windows, `~/.config/dont-stop-headset/` no Linux).
