# OpenAVR Remote — free remote control app for Pioneer AV receivers (Android & Windows)

**A free, open-source alternative to Pioneer iControlAV5**, which is no longer available on Android.
Control your Pioneer home-theater receiver over Wi-Fi from your Android phone or Windows 11 PC.

🇫🇷 [Version française](README.md)

![Screenshots](docs/apercu.png)

## ⬇️ Download

👉 **[OpenAVR-Remote.apk](../../raw/main/telechargements/OpenAVR-Remote.apk)** (Android 7+, version 1.0.0) · **[OpenAVR-Remote.exe](../../raw/main/telechargements/OpenAVR-Remote.exe)** (Windows 10/11, version 1.0.1)

Free, no ads, no account, no tracking. *(The app interface is currently in French; an English translation is planned — contributions welcome!)*

## ✨ Features

- **Volume**: rotary knob, +/− buttons, mute, phone volume keys
- **Inputs**: every input of the receiver, with your custom names
- **Listening modes**: Auto, Direct, Pure Direct, **Dolby Pro Logic II / IIx / IIz**, **DTS Neo:6 / Neo:X**, Stereo, Advanced Surround
- **Audio settings**: bass/treble, Sound Retriever, Phase Control, dialog enhancement, dynamic range (night mode), loudness, EQ, LFE attenuation, sound delay (lip-sync), virtual speakers
- **Speakers**: MCACC memories M1–M6, channel levels, speakers A/B, HDMI output, PQLS, display dimmer
- **FM/AM tuner** presets, **network / USB / Bluetooth playback**
- **Zone 2**, **on-screen receiver menu**, **sleep timer**, **scenes**
- **Automatic discovery** of the receiver on your network
- Windows: keyboard shortcuts (↑/↓ volume, M mute, P power) and mouse wheel

## 📻 Compatible receivers

Uses the Pioneer network control protocol (TCP port 8102 or 23).

- ✅ **Tested**: Pioneer **VSX-923**
- 🟡 **Likely compatible** (same protocol, please confirm): networked Pioneer receivers from about 2010–2016, e.g.
  VSX-921/922/924, VSX-1021/1022/1023/1024, VSX-1121/1122/1123/1124, VSX-528/529, VSX-830/930/1130, SC-LX55–SC-LX88, SC-2022, SC-1222…
- ❌ Newer Pioneer models (2017+, Onkyo-based) use a different protocol and are not supported yet.

**Tried another model?** Please report it in an [issue](../../issues)!

## 📲 Install

- **Android**: download the APK on your phone, open it, allow installing from this source.
- **Windows**: download the EXE and run it (no install). If SmartScreen warns, click **More info → Run anyway** (or right-click → Properties → **Unblock**).
- **Receiver setup (once)**: enable **Network Standby** (receiver web page → Network Setting) so the app can power it on.

## 🛠️ Build

- Android: `cd android && ./gradlew assembleRelease`
- Windows: `./windows/build.sh` (Go 1.24+)

## ⚖️ License

[MIT](LICENSE). Independent project, **not affiliated with Pioneer, Onkyo or Premium Audio Company**. Trademarks belong to their respective owners and are used only to describe compatibility.

*Keywords: Pioneer receiver remote app Android, Pioneer VSX-923 remote, iControlAV5 alternative, iControlAV5 replacement, Pioneer AVR remote Windows, Pioneer Wi-Fi remote.*
