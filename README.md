# Widget Notes

Widget Notes is a tiny notes app for Umbrel. Its main job is a home-screen widget that shows **one pinned note**.

You write notes in the app. When you pin a note, that note can appear on the Umbrel home screen with **Edit** and **New** buttons. The home screen cannot type, so those buttons open this app.

## Notes in this app are not private

Please read this before you install:

- The pinned note is visible on the Umbrel home screen.
- Umbrel reads the pinned note from this app with **no password**.
- Other apps on the Umbrel Docker network can request that same widget address and see the pinned note.
- Nothing is shown on the widget until you pin a note.
- Only the pinned note is returned. Other notes stay in the app, but they are still not encrypted.
- If you share this app with an Umbrel member account, that person can also use the widget.

Do not store passwords, recovery phrases, or anything you would not want on the home screen.

## Install on Umbrel

You need umbrelOS 2, because that is when home-screen widgets arrived.

1. Open the Umbrel App Store.
2. Open the menu for community app stores and add this store URL:

   `https://github.com/victorabarros/umbrel-widget-notes`

3. Open the **Widget Notes** store and install **Widget Notes**.
4. Open the app. Write a note, tap **Save**, then tap **Pin to home screen**.
5. Go back to the Umbrel home screen. Right-click the home screen and choose **Edit widgets**. You can also use Settings, then Widgets.
6. Add the Widget Notes widget. Umbrel allows up to 3 widgets on the home screen.

After that:

- The card shows the pinned note title and one short preview line.
- **Edit** opens that pinned note.
- **New** opens a blank note.
- The card refreshes about every 30 seconds.

If the app does not appear after you add the store, wait a minute and refresh. Community stores are not reviewed by Umbrel. Add only stores from people you trust.

## Use the app

- **New note** creates a note.
- **Save** writes the note.
- **Pin** puts that one note on the widget. Pinning a different note replaces the previous pin.
- **Unpin** clears the widget. The card then says “No note pinned”.
- **Delete** removes a note. If it was pinned, the widget clears.

Your notes stay on your Umbrel after a restart.

## First-time owner steps after this code is on GitHub

The app installs from a ready-made image on GitHub Container Registry. After the first successful image build on `main`, the package is often private. Umbrel cannot download a private image.

Make the package public once:

1. Open [https://github.com/victorabarros?tab=packages](https://github.com/victorabarros?tab=packages).
2. Open **umbrel-widget-notes**.
3. Open **Package settings**.
4. Under **Danger Zone**, choose **Change visibility**.
5. Choose **Public** and confirm.

Until that package is public, Umbrel installs will fail even if the store URL is correct.

The Umbrel package currently points at the version tag `0.1.0`. Later, the image can also be pinned by digest, which is the stricter form used by the official Umbrel App Store.

The store icon and pictures use GitHub links from the `main` branch. They appear after this project is on `main`.

## For developers

Nothing needs to be installed except Docker. The Makefile runs every main command in a container.

```bash
make lint
make test
make build
make run
```

- `make run` starts the app at [http://localhost:8080](http://localhost:8080) and keeps notes in `.data/`.
- `make test` runs the note and widget tests.
- `make lint` checks formatting and the Umbrel package files.
- `make build` builds the app image.

The widget address used by Umbrel is `/widgets/pinned`. It returns JSON in Umbrel’s `text-with-buttons` shape.

App source lives in `src/`. Umbrel only treats a top-level folder as an app when that folder contains `umbrel-app.yml`, so `src/` and `assets/` are ignored by the store.

## License

MIT. See [LICENSE](LICENSE).
