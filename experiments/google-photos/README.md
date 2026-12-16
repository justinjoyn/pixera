# Google Photos upload experiment

Use this standalone Go tool for [Pixera issue #3](https://github.com/justinjoyn/pixera/issues/3). It tests the official Google Photos Library API. It cannot search an entire account for existing photos. An upload can send every byte even when the Google Photos UI ultimately shows one item.

**Use a dedicated, disposable test account and synthetic media only.** Live uploads consume bandwidth, quota and possibly storage. A submission may change the quality of an existing Storage Saver item or cause binned content to reappear. The tool has no delete or cleanup command. Never give anyone your credentials or browser session.

**Quick links** · [Windows setup](#windows-setup-with-wsl-2) · [Google Cloud costs and quotas](#google-cloud-costs-and-quotas)

## 1. Build and test offline

On macOS or Linux, go straight to [Build the tool](#build-the-tool). On Windows, prepare Ubuntu first. You can build the tool, run the automated tests and generate fixtures without a Google Cloud project.

### Windows setup with WSL 2

Use Ubuntu in [Windows Subsystem for Linux](https://learn.microsoft.com/windows/wsl/install). The tool checks Unix file permissions on credentials and state. Keep these files in your Ubuntu home directory. The December 2026 trials completed browser sign-in from an Ubuntu WSL setup. Native PowerShell execution remains untested.

1. Open **PowerShell as Administrator** and install Ubuntu. Skip installation if you already have Ubuntu on WSL 2.

   ```powershell
   wsl --install -d Ubuntu
   ```

2. Restart Windows if prompted. Open Ubuntu once and create your Linux username and password. In PowerShell, run `wsl --list --verbose` and check that Ubuntu shows version `2`. If it shows `1`, close Ubuntu and run `wsl --set-version Ubuntu 2` using the distribution name from the list.
3. Open **Ubuntu**. Run all remaining shell commands in Ubuntu, including the Go and OAuth commands.

   ```sh
   cd ~
   sudo apt update
   sudo apt install -y unzip build-essential
   ```

4. Follow the [Linux Go installation instructions](https://go.dev/doc/install) inside Ubuntu. Choose the Linux archive for your processor (`uname -m` reports `x86_64` for amd64 or `aarch64` for arm64). Check that `go version` reports Go 1.26 or newer and `linux`. For the optional video and metadata tests, run `sudo apt install -y ffmpeg libimage-exiftool-perl`.
5. Save `pixera-photos-lab.zip` in Windows Downloads. Replace `YOUR_WINDOWS_USERNAME` with your Windows profile folder name. Adjust the path if your browser uses a different folder. Keep `DOWNLOADS` set for the OAuth client download in section 2.

   ```sh
   DOWNLOADS="/mnt/c/Users/YOUR_WINDOWS_USERNAME/Downloads"
   unzip "$DOWNLOADS/pixera-photos-lab.zip" -d "$HOME"
   cd "$HOME/pixera-photos-lab"
   ```

   If you have a repository checkout in Ubuntu, set `DOWNLOADS` as above and open `experiments/google-photos` in that checkout instead of extracting the ZIP.

### Build the tool

Use [Go 1.26 or newer](https://go.dev/doc/install) and a browser on the same computer. Run these commands from the directory containing this guide and `go.mod`. In a repository checkout, first run `cd experiments/google-photos` from the repository root. Keep this shell open through setup.

```sh
go version
go mod download
go test ./...
go vet ./...
umask 077
export PIXERA_LAB_DIR="$HOME/.pixera-photos-lab"
mkdir -p "$PIXERA_LAB_DIR"
chmod 700 "$PIXERA_LAB_DIR"
go build -buildvcs=false -o "$PIXERA_LAB_DIR/photos-lab" .
LAB="$PIXERA_LAB_DIR/photos-lab"
"$LAB" help
"$LAB" fixtures
```

The first build downloads Go dependencies. Tests use temporary files and a fake HTTP transport. They never contact Google. Run `go test -race ./...` on a supported host with a C compiler for the concurrency checks. Run `go version -m "$LAB"` to identify the build for your notes.

The generator makes ten distinct 800 × 600 JPEGs, D01.jpg through D10.jpg, in `$PIXERA_LAB_DIR/fixtures`. Existing files are preserved. Every live operation needs `--live` and asks you to type the dedicated account's primary email. You cannot upload an arbitrary path. Only simple filenames inside the fixtures directory are accepted.

Use a private, local directory outside Git and cloud backup folders. In a new shell, set `PIXERA_LAB_DIR` and `LAB` again. Keep separate directories for different accounts and OAuth projects.

## 2. Set up Google Cloud

### Google Cloud costs and quotas

**A small trial should cost nothing extra** if the test account has enough free storage and your internet plan covers the uploads. Check the following before enabling live access.

| Resource | What to budget for |
| --- | --- |
| Cloud project and OAuth | The tool runs on your computer. The project identifies the API client. No virtual machine, Cloud Storage bucket or paid hosting is needed, including for the second project in D04. Leave billing unlinked if permitted. If prompted to activate a paid service or trial, review the requirement before continuing. |
| Photos Library API | Standard use is subject to [Google's API quotas](https://developers.google.com/photos/overview/api-limits-quotas). Check **APIs & Services → Photos Library API → Quotas & System Limits** for the selected project. A single file can require several requests. If you hit a limit, pause and check the reset window. |
| Google Photos storage | A standard personal Google account includes 15 GB shared across Photos, Drive and Gmail. [Check the test account's remaining space](https://one.google.com/storage) before uploading. New originals and variants may use space. Both D04 projects upload to the same account. If space is low, use smaller fixtures or review [Google One plans](https://one.google.com/about/plans) for local pricing. |
| Internet data | Repeats and retries can send the same bytes again. Two full submissions of a 100 MB video use about 200 MB of upload data plus overhead, even if only one copy appears. Check your provider's rates on a metered connection. |

### Configure the project and sign in

1. Create a separate Google account with an empty Photos library. Open a dedicated browser profile for it. Verify the account at [Google Photos](https://photos.google.com/). Keep personal phone backups disconnected.
2. In the [Google Cloud console](https://console.cloud.google.com/projectcreate), choose **New Project**, give it a name such as **Pixera Photos Lab A**, create it and select it in the project picker.
3. Open [APIs & Services → Library](https://console.cloud.google.com/apis/library/photoslibrary.googleapis.com). Select **Photos Library API** (`photoslibrary.googleapis.com`) and click **Enable**. Confirm the selected project.
4. Open [Google Auth Platform](https://console.cloud.google.com/auth/overview). If prompted, choose **Get started**. Enter an app name, a monitored support email and a developer contact. Choose **External** for a consumer test account. Complete the consent setup. Keep the publishing status **Testing**.
5. Under **Audience → Test users**, click **Add users**, enter the dedicated account email and save. The Cloud project owner and the account receiving photos can differ.
6. Under **Data Access → Add or remove scopes**, add the following scopes. If the Photos scopes are missing from the picker, confirm the API is enabled and use the manual scope entry. Save the changes.

   | Scope | Purpose |
   | --- | --- |
   | `openid` and `https://www.googleapis.com/auth/userinfo.email` | Verify the signed-in identity and email before reading or sending media. The client requests the equivalent `email` alias. |
   | `https://www.googleapis.com/auth/photoslibrary.appendonly` | Transfer bytes and create test items. |
   | `https://www.googleapis.com/auth/photoslibrary.readonly.appcreateddata` | Check metadata and processing status of media the app can read. |

7. Open **Clients → Create client → Desktop app**. Give it a name and click **Create**. Download the JSON at creation time. A web client or service account will not work. Desktop clients support a loopback callback on a temporary port. There is no public redirect URI to register.
8. Put the JSON in the private lab directory. Substitute the actual downloaded filename. On Windows, use the `DOWNLOADS` path set in Ubuntu above. On macOS or Linux, the command defaults to `$HOME/Downloads`. Protect any remaining copy in Downloads.

```sh
DOWNLOADS="${DOWNLOADS:-$HOME/Downloads}"
install -m 600 "$DOWNLOADS/your-downloaded-client.json" "$PIXERA_LAB_DIR/client.json"
"$LAB" auth --live
```

9. Type the test email when prompted. Open the printed URL in the dedicated local browser profile within five minutes. Confirm the app, account and requested permissions, then grant access. Only continue if you recognise the client you just created. Return to the terminal after the browser reaches `127.0.0.1`. The tool checks the verified email and binds the lab to the OAuth client and Google subject.
10. Confirm offline refresh works before transferring any media.

```sh
"$LAB" refresh --live
```

Expect `auth_verified` and `refresh_verified`. The browser flow uses PKCE, a random state value and a loopback listener. Avoid remote shells and containers for this step. Keep the login URL, client JSON, tokens, receipts, signed session data and terminal history private.

**On Windows**, leave Ubuntu running and paste the printed URL into your Windows browser. If the browser cannot reach `127.0.0.1`, check [WSL localhost forwarding](https://learn.microsoft.com/windows/wsl/networking), then restart `"$LAB" auth --live` and use the new URL. Keep the callback local. There is no need to open a public firewall port.

## 3. Run the first duplicate test

Start with D02. It tests an import outside the API client.

**On Windows**, run `wslpath -w "$PIXERA_LAB_DIR/fixtures/D02.jpg"` in Ubuntu. Paste the resulting Windows path into the browser file picker's **File name** field to select the exact fixture.

1. In the dedicated Photos web UI, choose **Original quality** in backup settings if available. Record the setting. Upload **only** `$PIXERA_LAB_DIR/fixtures/D02.jpg` through the browser. Use the file picker's go-to-folder feature to reach the hidden directory.
2. Wait for the item to appear. Inspect its details, including dimensions, date and filename. Count visible copies of that specific image. Record the count and web client version.
3. Send the exact same file through the tool once.

```sh
"$LAB" upload --live --case D02 --file D02.jpg
"$LAB" check --live --case D02
"$LAB" report
```

4. Refresh the Photos UI and inspect **Recently added** and the relevant date in the library. Check for stacked items. Record the count again after processing settles. If the API cannot read a prior web import, retain the UI observation separately.
5. Compare the before and after counts with the byte and ID evidence below. A single visible result does not establish pre-upload discovery. Record inconclusive cases explicitly.

Then test two submissions from this client. The following command intentionally sends the same bytes twice. For individual UI counts between submissions, run it twice with `--repeat 1` instead.

```sh
"$LAB" upload --live --case D01 --file D01.jpg --repeat 2
"$LAB" check --live --case D01
```

## 4. Complete the matrix

Choose a fresh, visually distinct fixture for each independent trial. Keep the **same bytes** for both legs of an exact-copy trial. Record the first import method, app version, backup settings and any transformations. Confirm source hashes where possible. A phone export or Storage Saver conversion may change bytes.

| Case | First import | Second submission with the tool | What to compare |
| --- | --- | --- | --- |
| D01 | Lab A | Same file via Lab A | ID hashes and visible copies |
| D02 | Web | D02.jpg | Visible copies across import routes |
| D03 | Phone test account | D03.jpg | Backup quality and possible conversion. Use an isolated device with no other media. |
| D04 | Another app or Lab B | D04.jpg via Lab A | Separate OAuth projects, same destination |
| D05 | Web, D05.jpg | renamed.jpg with identical bytes | Effect of filename |
| D06 | Web, D06.jpg | metadata.jpg with a metadata-only edit | Different bytes, same pixels |
| D07 | Web, D07.jpg | compressed.jpg after re-encoding | Recompressed variant |
| D08 | Web, D08.mp4 | Same MP4 | Video processing and visible count |
| D09 | Web with Storage Saver and a large JPEG | Same full-resolution source | Quality difference, if any. Restore the test setting afterwards. |
| D10 | Optional disposable fixture already in the bin | Identical D10.jpg | Observe reappearance only if separately authorised. Otherwise leave untested. |

### Reproducing the December 2026 trials

The [live results](../../docs/research/google-photos-integration.md#live-results) record variations on this matrix. Use these controls to distinguish a repeated submission from a newly created item.

- **D03 and D04.** Record the count after the second upload separately for each route. For D04, check the first client's receipt both before and after the second client's submission.
- **D05.** Verify the first item in the UI before submitting the rename. F05 and F06 were renamed copies of D01 and D02 respectively. Record the initial and final counts, names, attribution and whether the returned ID matched the earlier receipt.
- **D06 and D07.** In the live runs each pair shared a filename. Put a copy of the unmodified source in a separate folder for the web upload, named `metadata.jpg` or `compressed.jpg` to match the tool's variant. Keep separate controls for metadata and recompression.
- **D08 and R01.** The live runs used 1920 × 1080 H.264/AAC MP4 files with embedded UTC timestamps. D08 was a 10-second web import first. R01 was a fresh 60-second API upload. The shorter examples below exercise the same workflows with different media.
- **D09.** Use two distinct images larger than 16 MP. The live case used a 6000 × 4000 JPEG. Confirm Storage Saver reduced both images before changing backup quality. After switching to Original quality, leave one untouched and submit only the other original. Check both at the same intervals. Compare dimensions, quality, visible counts and downloaded hashes before and after. Restore the test setting and avoid library-wide compression.
- **D10.** Only use a separately authorised disposable test item. Compare the active item and the bin after refreshing both views. Record whether their identifiers differ without publishing the identifiers. Leave the bin intact.

### Independent projects and variant fixtures

For D04, repeat the Cloud setup in a **second project** with the same test user. A second client in the original project is an insufficient control. For example, after downloading the second Desktop JSON, run the following in a subshell so subsequent commands use Lab A.

```sh
(
  original="$PIXERA_LAB_DIR"
  export PIXERA_LAB_DIR="$HOME/.pixera-photos-lab-b"
  mkdir -p "$PIXERA_LAB_DIR/fixtures"
  chmod 700 "$PIXERA_LAB_DIR"
  install -m 600 "$DOWNLOADS/second-client.json" "$PIXERA_LAB_DIR/client.json"
  cp "$original/fixtures/D04.jpg" "$PIXERA_LAB_DIR/fixtures/D04.jpg"
  "$LAB" auth --live && "$LAB" upload --live --case D04 --file D04.jpg
)
# Check the web UI before sending the second copy.
"$LAB" upload --live --case D04 --file D04.jpg
```

Optional controls use [ExifTool](https://exiftool.org/) and [FFmpeg](https://ffmpeg.org/download.html). Create the variants before the trial. Upload the original JPEG first through the web UI. Never change the source between the two legs.

```sh
F="$PIXERA_LAB_DIR/fixtures"
cp "$F/D05.jpg" "$F/renamed.jpg"
exiftool -o "$F/metadata.jpg" -EXIF:DateTimeOriginal="2025:04:05 08:34:05" \
  -EXIF:OffsetTimeOriginal="+05:30" "$F/D06.jpg"
ffmpeg -n -i "$F/D07.jpg" -map_metadata -1 -q:v 18 -frames:v 1 -update 1 "$F/compressed.jpg"
ffmpeg -n -f lavfi -i testsrc2=size=640x360:rate=24 -t 4 -c:v libx264 "$F/D08.mp4"
```

For example, after importing the unmodified D06 fixture through the web UI, use `"$LAB" upload --live --case D06 --file metadata.jpg`. Substitute the case and filename for each remaining row. Repeat controls with new fixtures and record the repetition count.

### Fidelity and processing

Use F01 through F99 for separate fidelity trials. Supply disposable samples of JPEG with an offset, HEIC, a supported RAW format, MOV and MP4. The generator creates JPEGs without EXIF. Use a separate fixture with a known timestamp, such as the ExifTool example applied to an unused file. Keep sensitive GPS and identifying metadata out of fixtures.

```sh
"$LAB" upload --live --case F01 --file sample.heic
"$LAB" check --live --case F01
```

Compare local dimensions, filename, embedded timestamp, timezone and duration with UI details and the returned metadata. Compare equivalent instants across timezones. Record the display timezone separately. For a video, repeat `check` later until ready or record the last observed state. Where an original download is available, compare hashes privately. Equal dimensions alone cannot establish original byte fidelity.

The tool accepts JPEG, PNG, HEIC, HEIF, DNG, CR2, NEF, ARW, MOV and MP4 extensions for testing. Google acceptance, RAW support and format limits still need validation.

## 5. Test recovery and credentials

Generate a separate video large enough for multiple chunks. This optional example needs FFmpeg with libx264.

```sh
ffmpeg -n -f lavfi -i testsrc2=size=1280x720:rate=30 -t 16 -c:v libx264 \
  -preset ultrafast -b:v 8M -pix_fmt yuv420p -metadata creation_time=2025-04-05T03:04:05Z \
  "$PIXERA_LAB_DIR/fixtures/R01.mp4"
"$LAB" upload --live --case R01 --file R01.mp4 --interrupt
"$LAB" resume --live
"$LAB" check --live --case R01
```

- **Pause and restart.** Expect `paused` after one non-final chunk, then a server offset in `resumed_at`. Small files pause before any bytes. Resume queries Google and sends the remainder only for an active session and unchanged fixture. Keep one pending transfer per lab.
- **Transient error.** For a transfer failure, inspect the HTTP code, allow time for recovery and run `resume --live` manually. For 401 check authorisation first. Respect quota limits and avoid retry loops. If the initial start failed there is no session to resume.
- **Expiry.** In a separate lab or at the end of testing, pause R02 with a fresh file. Wait beyond the [documented session lifetime](https://developers.google.com/photos/library/guides/resumable-uploads), then resume. Record actual elapsed time and the response. An inactive or expired session stays blocked.
- **Lost create response.** Run `go test -v -run 'TestLostCreateNeverRetries|TestRetryAndExpiry' .` offline. A lost or ambiguous creation response leaves a protected checkpoint. Neither resume nor a fresh upload will retry it. Inspect the test library manually. Keep any unresolved lab sealed and use a separate lab and new fixture for further trials.
- **Token longevity.** Record consent time and try `refresh --live` on day one and again after day seven without reauthorising. External projects in Testing can have seven-day refresh-token expiry. Record actual results. This manual test cannot demonstrate permanent unattended operation.
- **Revocation.** After other trials, remove the test app from the dedicated account's [third-party connections](https://myaccount.google.com/connections). Try `refresh --live` and record whether access stops. Use `auth --live` again only if further trials are needed.
- **Process stopped abruptly.** If the private `running` directory remains, confirm there is no active process before using `rmdir "$PIXERA_LAB_DIR/running"`. Leave `pending.json` intact.

## 6. Interpret and record the evidence

`"$LAB" report` reads local JSON lines. The last acknowledged receipt for each case is used by `check`. Each submission appears separately in the log.

| Field | Meaning |
| --- | --- |
| `utc`, `case`, `elapsed_ms` | Local observation time, fixture label and operation duration |
| `sha256`, `size` | Local content identity and byte size |
| `media_bytes_read_for_http` | Media bytes the HTTP client consumed during this invocation. Excludes headers and API JSON. On failure the server may have received fewer bytes. |
| `stage`, `http`, `item_code` | Experiment outcome, final HTTP status if received and any per-item error code |
| `id_sha256` | Hash of the returned media ID for comparison within a client. Different client scopes may yield incomparable IDs. |
| `filename_matches`, `width`, `height`, `creation_time`, `video_status` | Available API evidence. Missing fields remain unknown. |

`creation_acknowledged` means Google returned an item ID. Only the UI comparison can tell you how many copies you see. A failed read cannot prove absence. No result from this experiment enables automatic uploads in Pixera.

Copy this template into private notes for each trial. Publish only reviewed, sanitised summaries in the [integration research](https://github.com/justinjoyn/pixera/blob/main/docs/research/google-photos-integration.md) and link them to [issue #3](https://github.com/justinjoyn/pixera/issues/3). Avoid sharing raw logs, hashes, media IDs, account details, paths or screenshots of the library.

| Date / versions | Case / repetition | Source and quality | Expected | UI count before → after | Bytes / ID comparison | Fidelity / processing | Observed result and limits |
| --- | --- | --- | --- | --- | --- | --- | --- |
| YYYY-MM-DD | D02 / 1 | Web, original | Test for a second copy | Pending → pending | Pending | Pending | Untested |

If login fails, check the selected project, enabled API, test user, consent, Desktop client and callback on the same computer. For a 403 check the granted scopes, quota and app-created visibility. Keep client secrets and tokens outside support requests.

[Official upload guide](https://developers.google.com/photos/library/guides/upload-media) · [OAuth for desktop apps](https://developers.google.com/identity/protocols/oauth2/native-app) · [Photos authorisation](https://developers.google.com/photos/overview/authorization) · [API access changes](https://developers.google.com/photos/support/updates)
