# Upgrading from the BombeCam add-on

The Home Assistant add-on was called **BombeCam** and used the slug `bombecam`.
It is now **Osaio Local**, with the slug `osaio_local`. The Supervisor identifies
an add-on by its slug, so it sees a different add-on, and the two cannot share
state.

## What changes and what is lost

`/data` is the add-on's private, persistent folder. The Supervisor keys it on
the slug:

```python
# supervisor/addons/addon.py
@property
def path_data(self) -> Path:
    return Path(self.sys_config.path_addons_data, self.slug)
```

Removing an add-on deletes that folder:

```python
async def unload(self) -> None:
    def remove_data_dir():
        if self.path_data.is_dir():
            _LOGGER.info("Removing add-on data folder %s", self.path_data)
            remove_data(self.path_data)
```

So removing **BombeCam** deletes `/data/bombecam`, which holds:

| Path | What it is |
| --- | --- |
| `bombecam/profile.enc` | the saved Osaio profile: account, sessions, tokens |
| `bombecam/profile.key` | the key that decrypts the profile |
| `bombecam-net/state.json` | the cameras the local firewall blocks |

These do **not** live in `/data`, so they survive:

| Path | What it is |
| --- | --- |
| `/recordings` | recordings |
| `/config/custom_components/osaio_local` | the Home Assistant integration |
| the backup archive | if the backup included the add-on |

The add-on's own options (administrator name and password, Osaio email, camera
IPs, region) are stored by the Supervisor per slug too, so they are entered
again either way.

## Before you remove the old add-on

On Home Assistant OS the folders are on the host:

```
/mnt/data/supervisor/addons/data/bombecam/       <- old
/mnt/data/supervisor/addons/data/osaio_local/   <- new
```

They are only reachable from the host, not from an add-on: the Supervisor does
not mount another add-on's `/data` into a container. Use one of the two ways
below.

### With a backup (no SSH)

1. **Settings → System → Backups → Create backup**, and tick only **BombeCam**.
2. Keep the archive. Inside it, `data/` is the old `/data`.

This is the recommended way: it is the only one that works from the UI alone.

### With SSH on the host (port 22222)

```bash
cp -a /mnt/data/supervisor/addons/data/bombecam /mnt/data/bombecam-backup
```

Do this while the old add-on is stopped.

## Install and carry the profile across

1. Add the repository under **Settings → Apps → ⋮ → Repositories**:

   ```
   https://github.com/oxi-git/osaio-local
   ```

2. Install **Osaio Local** and start it once, so the Supervisor creates its
   `/data` folder.

3. Stop **Osaio Local** and put the old data back.

   **From the archive:** open the backup, and copy the contents of `data/`
   (the `bombecam/` and `bombecam-net/` folders) into the new add-on's `/data`.

   **From SSH:**

   ```bash
   cp -a /mnt/data/supervisor/addons/data/bombecam/. \
         /mnt/data/supervisor/addons/data/osaio_local/
   ```

   The folder inside stays `bombecam/`, because the add-on looks for
   `/data/bombecam/profile.enc` whatever the add-on is called:

   ```bash
   export BOMBECAM_PROFILE_PATH=/data/bombecam/profile.enc
   export BOMBECAM_PROFILE_KEY_FILE=/data/bombecam/profile.key
   ```

4. **Start Osaio Local.** The sign-in and the cameras are back.

5. **Restart Home Assistant**, so it loads the integration folder. On start the
   add-on removes `custom_components/bombecam` when the old add-on created it.

6. Under **Settings → Devices & services**, delete the old **BombeCam** entry
   and add **Osaio Local**.

7. Only now remove the old **BombeCam** add-on. Its `/data` is deleted at that
   point, which is why step 3 comes first.

## The automatic adoption path

Since 1.3.10 the add-on adopts a profile left in `/share` on start, which is
easier than copying into `/data` by hand:

1. On the host or through the Samba add-on, create `/share/osaio-local-migrate`.
2. Put `profile.enc`, `profile.key` and, if you want the firewall cameras,
   `state.json` from `/mnt/data/supervisor/addons/data/bombecam/bombecam/` and
   `.../bombecam-net/` into that folder.
3. Start **Osaio Local**. The log says:

   ```
   [addon] found a profile to adopt in /share/osaio-local-migrate (from the BombeCam add-on)
   [addon] adopted the saved profile; the sign-in and cameras come back
   ```

   It only runs when the new `/data` has no profile yet, so it never overwrites
   a profile you created. The files are moved to `adopted/` afterwards, so a
   restart does not repeat the copy.

`profile.enc` without `profile.key` is left alone: without the key the profile
cannot be decrypted, and the log says so.

## If you skip all of this

You start with an empty profile: sign in to Osaio again and add the cameras
once more. Recordings and the integration are unaffected. Nothing else breaks.
