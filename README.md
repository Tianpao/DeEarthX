# Welcome to Your New Wails3 Project!

Congratulations on generating your Wails3 application! This README will guide you through the next steps to get your project up and running.

## Supported modpack imports

- CurseForge ZIP (`manifest.json`)
- Modrinth MRPACK (`modrinth.index.json`), including PCL ZIPs containing `modpack.mrpack`
- MultiMC / Prism Launcher exported ZIP (`mmc-pack.json`, format version 1)
- Single game version folder, dropped on the home page (drag and drop only;
  the file picker accepts archives only)

Folder imports read only `<folder>/<folder>.json`: `patches[].id == "game"`
provides the Minecraft version, and `forge`, `fabric` or `neoforge` provides the
loader version. No `inheritsFrom`, `mmc-pack.json`, launcher-specific parser or
version guessing from folder names is used for this import type. The home page
shows a folder icon, instance name and both versions before starting.

Game files (including `mods/` and `config/`) are copied directly using the existing
client-file blacklist. The same-named version JSON/JAR and `.hmcl/` are skipped;
mod JARs are retained. Source files are never changed, links are skipped, existing
output files are preserved, and overlapping source/output directories are rejected.
The copied instance then uses the existing mod filtering and loader/template
installation pipeline. Archive imports remain available.

To validate the three local sample folders without installing loaders or changing
the source, set `DEEARTHX_TEST_VERSIONS` to `D:\mc\.minecraft\versions` and run
`go test ./backend/download -run TestRealVersionDirectories -v -count=1`.

MultiMC / Prism imports support Forge, NeoForge and Fabric. The manifest may be
at the archive root or inside a single instance directory; game files must be
in `.minecraft/` or `minecraft/` next to the manifest. Import the exported ZIP,
not the standalone `mmc-pack.json`. Mods, configs and other game files are copied
into the server instance, using the existing client-file blacklist and mod
filtering pipeline. Launcher metadata is not copied, and existing instance
files are preserved. Vanilla-only instances, unsupported/custom components
(including Quilt), multiple loaders and ambiguous game directories are rejected.

## Getting Started

1. Navigate to your project directory in the terminal.

2. To run your application in development mode, use the following command:

   ```
   wails3 dev
   ```

   This will start your application and enable hot-reloading for both frontend and backend changes.

3. To build your application for production, use:

   ```
   wails3 build
   ```

   This will create a production-ready executable in the `build` directory.

## Exploring Wails3 Features

Now that you have your project set up, it's time to explore the features that Wails3 offers:

1. **Check out the examples**: The best way to learn is by example. Visit the `examples` directory in the `v3/examples` directory to see various sample applications.

2. **Run an example**: To run any of the examples, navigate to the example's directory and use:

   ```
   go run .
   ```

   Note: Some examples may be under development during the alpha phase.

3. **Explore the documentation**: Visit the [Wails3 documentation](https://v3.wails.io/) for in-depth guides and API references.

4. **Join the community**: Have questions or want to share your progress? Join the [Wails Discord](https://discord.gg/JDdSxwjhGf) or visit the [Wails discussions on GitHub](https://github.com/wailsapp/wails/discussions).

## Project Structure

Take a moment to familiarize yourself with your project structure:

- `frontend/`: Contains your frontend code (HTML, CSS, JavaScript/TypeScript)
- `main.go`: The entry point of your Go backend
- `app.go`: Define your application structure and methods here
- `wails.json`: Configuration file for your Wails project

## Next Steps

1. Modify the frontend in the `frontend/` directory to create your desired UI.
2. Add backend functionality in `main.go`.
3. Use `wails3 dev` to see your changes in real-time.
4. When ready, build your application with `wails3 build`.

Happy coding with Wails3! If you encounter any issues or have questions, don't hesitate to consult the documentation or reach out to the Wails community.
