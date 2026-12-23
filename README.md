# OpenAVR Remote — télécommande gratuite pour amplis Pioneer (Android & Windows)

**Une alternative gratuite et open source à Pioneer iControlAV5**, qui n'est plus disponible sur Android.
Pilotez votre ampli home-cinéma Pioneer en Wi-Fi depuis votre téléphone Android ou votre PC Windows 11.

🇬🇧 [English version](README.en.md)

![Aperçu](docs/apercu.png)

## ⬇️ Télécharger

| Appareil | Fichier |
|---|---|
| Android 7 ou plus récent (version 1.0.0) | 👉 **[OpenAVR-Remote.apk](../../raw/main/telechargements/OpenAVR-Remote.apk)** |
| Windows 10 / 11 (version 1.0.1) | 👉 **[OpenAVR-Remote.exe](../../raw/main/telechargements/OpenAVR-Remote.exe)** |

Gratuit, sans publicité, sans compte, sans collecte de données.

## ✨ Fonctions

- **Volume** : grand bouton rotatif, boutons +/−, muet, touches volume du téléphone
- **Sources** : toutes les entrées de l'ampli, avec les noms que vous leur avez donnés
- **Modes d'écoute** : Auto, Direct, Pure Direct, **Dolby Pro Logic II / IIx / IIz**, **DTS Neo:6 / Neo:X**, Stéréo, Advanced Surround (Action, Drama, Sports…)
- **Réglages audio** : graves/aigus, Sound Retriever, Phase Control, dialogues, mode nuit (plage dynamique), loudness, égaliseur, atténuation LFE, retard du son (lip-sync), enceintes virtuelles
- **Enceintes** : mémoires MCACC M1–M6, niveau de chaque enceinte, enceintes A/B, sortie HDMI, PQLS, luminosité de l'afficheur
- **Radio FM/AM** (stations mémorisées), **lecture** réseau / USB / Bluetooth
- **Zone 2**, **menu de l'ampli sur la TV**, **minuterie de veille**
- **Scènes** : rappel en un geste d'une source + volume + mode
- **Recherche automatique** de l'ampli sur le réseau
- Version Windows : raccourcis clavier (↑/↓ volume, M muet, P marche/arrêt) et molette de la souris

## 📻 Amplis compatibles

L'appli utilise le protocole réseau des amplis Pioneer (port TCP 8102 ou 23).

- ✅ **Testé** : Pioneer **VSX-923**
- 🟡 **Probablement compatibles** (même protocole, à confirmer) : amplis Pioneer en réseau d'environ 2010 à 2016, par exemple
  VSX-921, VSX-922, VSX-924, VSX-1021, VSX-1022, VSX-1023, VSX-1024, VSX-1121, VSX-1122, VSX-1123, VSX-1124,
  VSX-528, VSX-529, VSX-830, VSX-930, VSX-1130, SC-LX55 à SC-LX88, SC-2022, SC-1222…
- ❌ Les modèles Pioneer plus récents (2017 et après, conçus avec Onkyo) utilisent un autre protocole et ne sont pas pris en charge pour l'instant.

**Vous avez essayé avec un autre modèle ?** Dites-le dans un [ticket (Issues)](../../issues) pour compléter la liste !

## 📲 Installation

### Android
1. Téléchargez `OpenAVR-Remote.apk` ([lien direct](../../raw/main/telechargements/OpenAVR-Remote.apk)) **sur votre téléphone**.
2. Ouvrez le fichier. Android demande d'autoriser l'installation d'applis « de cette source » : acceptez.
3. Lancez **OpenAVR Remote** : il cherche l'ampli tout seul.

### Windows 10 / 11
1. Téléchargez `OpenAVR-Remote.exe` et placez-le où vous voulez (aucune installation).
2. Au premier lancement, Windows peut afficher « Windows a protégé votre ordinateur » :
   cliquez sur **Informations complémentaires** puis **Exécuter quand même**
   (ou : clic droit sur le fichier → Propriétés → cocher **Débloquer**).
3. Une fenêtre s'ouvre (elle utilise Microsoft Edge, déjà présent sur Windows).

### Réglage de l'ampli (une seule fois)
Pour pouvoir **allumer** l'ampli depuis l'appli, activez **Network Standby** :
ouvrez l'adresse IP de l'ampli dans un navigateur → *Network Setting* → *Network Standby* → **ON**
(ou via le menu de l'ampli à l'écran). Le téléphone / PC doit être sur le même réseau que l'ampli.

## ❓ Problèmes fréquents

- **L'ampli n'est pas trouvé** : vérifiez le Wi-Fi, activez *Network Standby*, ou saisissez l'adresse IP de l'ampli dans ⚙ (visible dans le menu réseau de l'ampli ou dans votre box).
- **Connexion refusée** : essayez le port **23** au lieu de 8102 dans ⚙. Fermez les autres applis qui pilotent l'ampli (certains modèles limitent le nombre de connexions).
- **Un bouton ne fait rien** : certaines fonctions n'existent pas sur tous les modèles ou toutes les sources. Activez le *journal technique* dans ⚙ et joignez-le à un [ticket](../../issues).

## 🛠️ Compiler soi-même

- **Android** : `cd android && ./gradlew assembleRelease` (JDK 17+, SDK Android 34)
- **Windows** : `./windows/build.sh` (Go 1.24+)
- L'interface est partagée : `web/index.html`.

## ⚖️ Licence et mentions

Logiciel libre sous licence [MIT](LICENSE).
Projet indépendant, **non affilié à Pioneer, Onkyo ni Premium Audio Company**. « Pioneer », « iControlAV », « MCACC », « Dolby », « DTS » sont des marques de leurs propriétaires respectifs, citées uniquement pour indiquer la compatibilité.

*Mots-clés : télécommande ampli Pioneer Android, Pioneer VSX-923 remote app, iControlAV5 alternative, iControlAV5 remplacement, Pioneer AVR remote Windows, application Pioneer receiver Wi-Fi.*
