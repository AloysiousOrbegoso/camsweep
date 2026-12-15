# What CamSweep cannot do

**"Nothing found" means nothing was found on the parts of the network CamSweep could see. It does not
mean there are no cameras.** Do the [physical checklist](PHYSICAL_CHECKLIST.md) as well.

## Cameras it will not see

- Cameras that record to a memory card and use no network.
- Cameras that use a mobile (cellular) connection.
- Cameras on a different Wi-Fi network or network segment from yours.
- Cameras on a wired network that is separate from the guest Wi-Fi.
- Cameras that are switched off, asleep or recording only now and then.
- Devices that stay silent: no open ports and no answer to discovery. They may show up as an
  unknown device with a low score.

## Networks that hide devices

Many hotel and guest networks stop guests from reaching each other ("client isolation"). CamSweep
warns you when only the router answered, but partial isolation cannot always be detected.

On a network larger than 1024 addresses, only the /24 around your own address and the gateway are
scanned.

Only IPv4 is scanned.

## Results that can be wrong

- **False alarms.** Video doorbells, baby monitors, smart displays and some smart plugs can score
  high. A score is a reason to look, not proof.
- **Missed cameras.** A cheap camera with an unfamiliar chip and no usual ports can score low.
- **Checked on models, not field data.** The score weights are tested against modeled devices and a
  virtual network (see [VALIDATION.md](VALIDATION.md)). Some cases are known to be wrong: a Tuya
  smart plug can look like a camera, and some cheap cameras score too low.
- **Few Wi-Fi name patterns.** Only names whose format was confirmed from a published source are
  matched (currently Yoosee `GW_AP_...` and Blink `BLINK-xxxx`). Many cameras will not be flagged by
  name.

## Wi-Fi check

- A flagged network is only a hint. It may belong to a neighbor.
- **Windows** 11 24H2 and later may hide network names until Location access is allowed.
- **macOS** hides network names and addresses from apps without Location access, and CamSweep does
  not yet ask for that access itself. Expect missing names.
- **Linux** needs NetworkManager (`nmcli`), or `iw` run as root.

## Testing so far

| | Windows | Linux | macOS |
|---|---|---|---|
| Network scan | Tested (wired) | Tested in a virtual machine | Untested |
| Nearby Wi-Fi | Tested | Parser tests only | Untested |
| Desktop app | Tested | Untested | Untested |

Linux was run in a virtual machine with no Wi-Fi radio, so only the network scan was exercised. macOS
is built and tested in CI but has not been run; it will be checked in a later build and should be
treated as experimental. Details are in [TESTING.md](TESTING.md).
