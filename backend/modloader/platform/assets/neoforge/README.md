# NeoForge mirror bootstrapper

Production copy of the NeoForge entry point developed in
`tools/forge-install-bootstrapper`, based on
<https://github.com/bangbang93/forge-install-bootstrapper> (WTFPL; see LICENSE).
The compiled JAR is embedded in DeEarthX and written to the instance's
`.dex/neoforge-install-bootstrapper.jar`. It contains only the bootstrapper
classes and license, not the original installer or Gson.

Build with a JDK and a trusted original NeoForge installer (provides Gson):

```powershell
javac --release 17 -cp C:\path\neoforge-installer.jar -d C:\temp\neo-classes backend/modloader/assets/neoforge/NeoForgeInstaller.java
jar --create --file backend/modloader/assets/neoforge/neoforge-install-bootstrapper.jar -C C:\temp\neo-classes . -C backend/modloader/assets/neoforge LICENSE
```

Automatic NeoForge setup uses this bootstrapper when `mirror.bmclapi` is true;
with the setting off it runs the original installer directly. Exported manual
packs always include `install_china.bat` and executable `install_china.sh`, which
invoke the bootstrapper with the original installer on the classpath. They use
Java from the destination machine's PATH and change to the script directory.

Maven artifact URLs are mapped to BMCLAPI in memory; original checksums,
processors and installer JAR remain intact. Vanilla metadata/server, classifiers
and processor-internal requests are not rewritten. This is not an offline or
fully mirrored installation. No proxy is hardcoded. Unsupported Maven hosts
fail explicitly. The Java 17 class target is for bootstrapper compatibility;
the selected NeoForge/Minecraft version may require a newer Java runtime.
