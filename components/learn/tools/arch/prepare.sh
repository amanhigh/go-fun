#!/usr/bin/env bash
# Arch Linux Preparation Script
# ------------------ RUN ------------------
# pacman -Sy git; git clone https://github.com/amanhigh/go-fun;
# cd go-fun/components/learn/tools/arch; ./prepare.sh n --root /dev/sdz2 --efi /dev/sdz1; ./setup.sh

# ------------------ Usage / Parser ------------------
usage() {
  cat <<'EOF'
Arch Linux Preparation Script

Usage: prepare.sh <y|n> --root <partition> --efi <partition>
       prepare.sh <y|n> --disk <disk>

  <y|n>       Encrypt the root partition with LUKS (y) or leave it plain (n).
              Required.
  --root      Root (btrfs) partition. Used with --efi.
  --efi       EFI system partition. Used with --root.
  --disk      Whole disk to prepare. Used instead of --root and --efi.
  -h, --help  Show this help and exit.

--root/--efi mounts the existing layout writable and skips preparation.
--disk prepares the whole disk; preparation steps ask first; EFI 1, root 2.

A partition is /dev/sdz2, /dev/disk/by-uuid/1111-2222 or UUID=1111-2222.

All ids above are dummies; use the ids of your machine (lsblk -f, findmnt, blkid).
EOF
}

# Usage errors print the help on stderr and exit non zero.
die() {
  echo "prepare.sh: $*" >&2
  usage >&2
  exit 1
}

# Canonical device path. UUID= is normalised to its by-uuid link, which must
# exist, so an unknown UUID fails. A direct path is canonicalised with readlink
# -f, which tolerates a missing final node under an existing /dev directory, so
# a blank disk can still be selected before its partitions exist.
# A failure dies here, so callers must propagate the failed substitution.
resolve_device() {
  local path=$1 resolved
  case $path in
    UUID=*) path=/dev/disk/by-uuid/${path#UUID=} ;;
  esac
  case $path in
    /dev/disk/by-uuid/*) resolved=$(readlink -e -- "$path") ;;
    *) resolved=$(readlink -f -- "$path") ;;
  esac
  [ -n "$resolved" ] || die "$1 does not resolve to a device"
  printf '%s\n' "$resolved"
}

# Help is only accepted on its own: no arguments, or a single -h/--help.
if [[ $# -eq 0 || ( $# -eq 1 && ( $1 == -h || $1 == --help ) ) ]]; then
  usage
  exit 0
fi

encrypt=""
root=""
efi=""
disk=""

while [ "$#" -gt 0 ]; do
  case $1 in
    -h|--help)
      die "$1 must be used alone"
      ;;
    --root|--efi|--disk)
      [ "$#" -ge 2 ] && [ -n "$2" ] || die "$1 requires a value"
      case $1 in
        --root) [ -z "$root" ] || die "duplicate --root"; root=$2 ;;
        --efi) [ -z "$efi" ] || die "duplicate --efi"; efi=$2 ;;
        --disk) [ -z "$disk" ] || die "duplicate --disk"; disk=$2 ;;
      esac
      shift 2
      ;;
    -*)
      die "unknown option $1"
      ;;
    *)
      [ -z "$encrypt" ] || die "unexpected argument $1, expected a single 'y' or 'n'"
      encrypt=$1
      shift
      ;;
  esac
done

case $encrypt in
  y|n) ;;
  "") die "missing <y|n> argument" ;;
  *) die "invalid <y|n> argument $encrypt" ;;
esac

# Exactly one input mode: whole disk, or both mount partitions. Validation runs
# before any probe or prompt so a bad invocation never touches a device.
if [ -n "$disk" ]; then
  { [ -z "$root" ] && [ -z "$efi" ]; } || die "--disk cannot be combined with --root or --efi"
else
  [ -n "$root" ] || die "missing --root partition"
  [ -n "$efi" ] || die "missing --efi partition"
fi

# ==================== Device Resolution ====================
# Inputs are resolved once, before any write, so a repartition cannot invalidate
# the captured paths. Disk mode canonicalises the disk, then derives the mount
# partitions: they may not exist yet, so they are never resolved.
if [ -n "$disk" ]; then
  disk=$(resolve_device "$disk") || exit $?
  case $disk in
    *[0-9]) boot=${disk}p1; root=${disk}p2 ;;
    *) boot=${disk}1; root=${disk}2 ;;
  esac
else
  root=$(resolve_device "$root") || exit $?
  boot=$(resolve_device "$efi") || exit $?
fi

orig_root=$root

# ==================== Operational Body ====================
echo -en "\033[1;32m Root: $root, Boot: $boot, Disk: $disk, Encrypt: $encrypt \033[0m \n";
[ -n "$disk" ] && parted "$disk" print

################## Basics #####################
# Ctrl+d to exit anywhere
# loadkeys dvorak
echo -en "\033[1;33m Basic Chceks \033[0m \n";
echo -en "\033[1;34m UEFI Verify Value: 64 \033[0m \n";
cat /sys/firmware/efi/fw_platform_size

## Network Check ##
# ip addr show (Check inet value)
ping archlinux.org -c1

# Time Check
timedatectl

################## Disk Setup #####################
# TASK: LVM Setup

# Mount-only (--root/--efi) reuses an existing layout, so nothing is
# partitioned, formatted or created. Only --disk prepares storage.
format="n"
if [ -n "$disk" ]; then
  echo -en "\033[1;33m Partition $disk (y/N) ?\033[0m \n";
  read confirm
  if [ "$confirm" == 'y' ]; then
    echo -en "\033[1;34m Partitioning $disk \033[0m \n";
    # BUG: [HIGH] Partitioning failures are ignored, allowing subsequent formatting against an unintended or incomplete partition layout.
    parted "$disk" mklabel gpt
    parted "$disk" mkpart primary fat32 1MiB 301MiB
    parted "$disk" set 1 esp on
    parted "$disk" mkpart primary btrfs 301MiB 100%
    parted "$disk" print
  else
    echo -en "\033[1;34m Skipping Disk Partitioning \033[0m \n";
  fi

  ## Format ##
  echo -en "\033[1;33m Format $boot and $root (y/N) ?\033[0m \n";
  read format
  if [ "$format" == 'y' ]; then
    # BUG: [HIGH] EFI formatting failures are ignored, allowing the script to continue formatting and mounting the root partition on a disk with an unusable boot partition.
    mkfs.fat -F32 "$boot" -n BOOT

    if [ "$encrypt" == 'y' ]; then
      # --type luks2 has Limited Support in Grub
      # BUG: [HIGH] LUKS formatting failures are ignored, allowing the script to open and format an existing encrypted volume as if it were newly created.
      cryptsetup luksFormat --type luks1 "$root"
    fi
  else
    echo -en "\033[1;34m Skipping Disk Formatting \033[0m \n";
  fi
else
  echo -en "\033[1;34m Mount Only: Skipping Partitioning and Formatting \033[0m \n";
fi

## Unlock ##
# A failed unlock stops here, so root never points at a mapper that did not open.
if [ "$encrypt" == 'y' ]; then
  # BUG: [HIGH] An existing cryptroot mapping is reused without verifying its backing device, potentially formatting or mounting the wrong partition.
  [ -e /dev/mapper/cryptroot ] || cryptsetup open "$root" cryptroot || exit $?
  root=/dev/mapper/cryptroot
fi

## Format Root ##
# Confirmed formatting continues after unlocking.
if [ "$format" == 'y' ]; then
  # BUG: [HIGH] Root filesystem formatting failures do not stop subsequent mounting and subvolume creation on an existing filesystem.
  mkfs.btrfs "$root" -L ROOT
  #swapon /dev/sda3

  echo -en "\033[1;34m Creating Sub Partitions \033[0m \n";
  # A failed temp mount stops before any subvolume command runs.
  # BUG: [HIGH] An existing /mnt mount bypasses mounting the selected root, allowing subvolume creation on an unrelated filesystem.
  mountpoint -q /mnt || mount "$root" /mnt || exit $?
  # BUG: [MEDIUM] Subvolume creation failures are ignored, allowing later mount steps to proceed against missing subvolumes.
  btrfs sub cr /mnt/@
  btrfs sub cr /mnt/@home
  btrfs sub cr /mnt/@log
  btrfs sub cr /mnt/@snapshots
fi

echo -en "\033[1;33m Mounting Drives \033[0m \n";
# Mount ROOT at Subvolume @
# A temporary mount from the formatting step is unmounted first, before the remount.
if mountpoint -q /mnt; then
  umount /mnt || exit $?
fi
mountpoint -q /mnt || mount -o subvol=@ "$root" /mnt || exit $?

# Create directory for each partitions and subvolumes (fresh disk only):
if [ -n "$disk" ]; then
  mkdir -p /mnt/{root,etc,boot/efi,home,var/log,.snapshots}
fi

# Each mount stops the script on failure; successful mounts are required for later writes.
MOUNT_OPT="defaults,noatime,discard=async,ssd,space_cache,compress=zstd"
mountpoint -q /mnt/home || mount -o $MOUNT_OPT,subvol=@home "$root" /mnt/home || exit $?
mountpoint -q /mnt/var/log || mount -o $MOUNT_OPT,subvol=@log "$root" /mnt/var/log || exit $?
mountpoint -q /mnt/.snapshots || mount -o $MOUNT_OPT,subvol=@snapshots "$root" /mnt/.snapshots || exit $?
mountpoint -q /mnt/boot/efi || mount "$boot" /mnt/boot/efi || exit $?
findmnt -R -M /mnt

# Crypt File
# Both modes report the keyfile; only --disk offers generating a missing one.
if [ "$encrypt" == 'y' ]; then
  if [ -f /mnt/root/crypt.keyfile ]; then
    echo -en "\033[1;34m Keyfile: present \033[0m \n";
  else
    echo -en "\033[1;34m Keyfile: missing \033[0m \n";
  fi
fi

if [ "$encrypt" == 'y' ] && [ -n "$disk" ] && [ ! -f /mnt/root/crypt.keyfile ]; then
  echo -en "\033[1;33m Generate Crypt File (y/N) ?\033[0m \n";
  read confirm
  if [ "$confirm" == 'y' ]; then
    echo -en "\033[1;34m Generating Crypt File \033[0m \n";
    # BUG: [MEDIUM] Keyfile generation, permission, key enrollment, and LUKS header backup failures are ignored, allowing encryption setup to report success while incomplete.
    dd bs=512 count=4 if=/dev/random of=/mnt/root/crypt.keyfile iflag=fullblock
    chmod 000 /mnt/root/crypt.keyfile
    cryptsetup luksAddKey "${orig_root}" /mnt/root/crypt.keyfile

    echo -en "\033[1;34m LUKS header backup \033[0m \n";
    cryptsetup luksHeaderBackup "${orig_root}" --header-backup-file /mnt/root/lukshdr.img
  else
    echo -en "\033[1;34m Skipping Crypt File \033[0m \n";
  fi
fi

if [ -n "$disk" ]; then
  echo -en "\033[1;33m Generate Fstab (y/N) ?\033[0m \n";
  read confirm
  if [ "$confirm" == 'y' ]; then
    # Generated into a same-directory temp file and renamed, so a partial file
    # never becomes fstab; the trap cleans the temp file when a step fails.
    fstab=/mnt/etc/fstab
    fstab_tmp=$(mktemp "$fstab.XXXXXX") || exit $?
    trap 'rm -f "$fstab_tmp"' EXIT

    genfstab -U /mnt > "$fstab_tmp" || exit $?

    # Backed up before replacement; an existing fstab keeps its mode, a fresh one gets 0644.
    if [ -e "$fstab" ]; then
      cp "$fstab" "$fstab.bkp" || exit $?
      chmod --reference="$fstab" "$fstab_tmp" || exit $?
    else
      chmod 0644 "$fstab_tmp" || exit $?
    fi

    mv "$fstab_tmp" "$fstab" || exit $?
    trap - EXIT

    cat "$fstab"
    echo -en "\033[1;34m Diff Backup:$fstab.bkp \033[0m \n";
    if [ -e "$fstab.bkp" ]; then
      diff "$fstab" "$fstab.bkp"
      diff_status=$?
      # diff reports differences with 1; anything higher is a real failure.
      [ "$diff_status" -le 1 ] || exit $diff_status
    fi
  else
    echo -en "\033[1;34m Skipping Fstab Generation \033[0m \n";
  fi
else
  # Mount Only Report: state only, never repair.
  echo -en "\033[1;34m Mount Only Report \033[0m \n";
  if [ -f /mnt/etc/fstab ]; then
    echo -en "\033[1;34m Fstab: present \033[0m \n";
  else
    echo -en "\033[1;34m Fstab: missing \033[0m \n";
  fi
fi

################## Useful Command #####################
# Tutorials
# - https://wiki.archlinux.org/title/Installation_guide
# - https://www.youtube.com/watch?v=DPLnBPM4DhI
# - https://www.learnlinux.tv/arch-linux-full-installation-guide/
## Commands ##
# Ttys - Ctrl + Alt + F1-F10

## Wifi - iwctl ##
# device list
# station wlan0 scan
# station wlan0 connect <sid> -P <password>
# station wlan0 show
# Network Manager
# nmtui
# nmcli device list wifi connect <ssid> password <password>
# lsusb (-s -v)

# iwd Auto Setup Wifi using <Sid> and <Password>
# iwctl --passphrase <password> station wlan0 connect <ssid>
# Ensure password is remembered on reboot


## Setup Partitions ##
# Disk Info: fdisk -l ; lsblk (-f) ; findmnt ; df -hl ; blkid (UID)

# fdisk /dev/sda
# Partition Table: GPT (g) or MBR (Backward Compaitable)
# Layout: Boot:/mnt/efi (300MB+), Swap (500MB+), Root:/mnt, Home:/home, Others:
# n - Create Partition, Size (+500M,+5G)
# d - Delete Partition
# p - Print Current Layout
# w - Write Configuration
# t - Set Type (EF: UEFI, 8E: LVM) / GPT (1.EFI System)

# parted /dev/sda
# Partion Table: mklabel gpt, mklabel msdos
# mkpart primary fat32 1MiB 300MiB
# set 1 boot on, set 1 esp on
# mkpart primary btrfs 300MiB 100%
# print - Print Partions
# rm 1 - Delete Partiton One
# quit - save and exit


## Move/Resize/Backup/Restore Partition ##
# Clone: partclone.btrfs -c -d -s /dev/sda2 -o cloned.img
# Restore: partclone.btrfs -r -s cloned.img -o /dev/sdb1
# Block Copy: partclone.btrfs -b -s /dev/sda2 -o /dev/sdb1
# btrfstune -u /dev/sda2; lsblk -f; (Change UUID)
# mount /dev/sdb1 /mnt (Target Mount);
# btrfs filesystem resize max /mnt (Fix Size)
# arch-chroot /mnt (New Disk: Verify Size and Files)
# Refresh fstab, grub-install --recheck and grub-mkconfig -o /boot/grub/grub.cfg

## Ram Filesystem ##
# tmpfs - Stays in Swap
# mount -t ramfs -o size=2g ram_bkp /backup

## LUKS Headers ##
# cryptsetup luksHeaderBackup /dev/device --header-backup-file /mnt/backup/file.img
# cryptsetup -v --header /mnt/backup/file.img open /dev/device test
# cryptsetup luksHeaderRestore /dev/device --header-backup-file ./mnt/backup/file.img

## Mounts ##
# findmnt or mount - Show all Mounts
# mount (-a Fstab) - Mount all Partitions in /etc/fstab
# umount /mnt (-a All) (-R Recursive)

#### BTRFS ####
# btrfs check /dev/sdb1 (Check Disk for Errors)
## Subvolumes ##
# btrfs sub li /mnt
# btrfs sub cr /mnt/@snapshots
# btrfs sub del /mnt/@snapshots
# btrfs su sh @home
# Defaults
# btrfs sub get-default /mnt
# btrfs sub set-default 5 /mnt (Root Disk)
# Repair
# btrfs scrub start /
# btrfs balance start /
# Clean
# https://www.techrepublic.com/article/how-to-rebalance-your-btrfs-filesystem-on-your-linux-data-center-servers/
# btrfs fi df /
# btrfs fi usage -h /
# sudo btrfs balance start / (Btrfs Assistant)

#### Snapshot ####
# https://archive.kernel.org/oldwiki/btrfs.wiki.kernel.org/index.php/SysadminGuide.html#Managing_Snapshots
## Create
# btrfs sub snap -r /mnt/@ /mnt/@snapshots/root-backup (-r Readonly) [Snapshot Create]
## Restore
# mount -o subvol=@snapshots/root-backup /dev/sda2 /mnt/root-readonly (Temp Mount)
# Writable: Refer Snapper Restore
## Snapshot Restore ##
# Mount Mapper (/dev/mapper/cryptroot) to /all
# Delete `/all/@`
# btrfs sub snap /all/@snapshots/<latest>/snapshot /all/@
# reboot
## Backup Image ##
# btrfs send /home/.snapshots/2/snapshot/ > home.img
# btrfs recieve /restore/home < home.img
## Delete
# btrfs sub del /.snapshots/base/
# btrfs sub del --subvolid 271 / (Delete Root)
# rm -rf /mnt/@ (Change Default SubVol before this)
# btrfs filesystem du -s /.snapshots (Snapshot Size)
## Properties
# btrfs property list -ts /.snapshots/8/snapshot/
# btrfs property get -ts /.snapshots/8/snapshot/ ro
# btrfs property set -ts /.snapshots/8/snapshot/ ro false (Writeable Snapshot)

############### Snapper ############
# https://www.youtube.com/watch?v=sm_fuBeaOqE
## Explore Snapshots
# mount -o subvolid=5 /mnt (Mount Top Disk, No Sub Volume)
# cat /mnt/@snapshots/7/inf.xml
# Writable Restore
# rm -rf /mnt/@ (Change Default SubVol Before: BTRFS:Defaults Section)
# btrfs sub snap /mnt/@snapshots/7/snapshot /mnt/@

#### Encrypted External Disks #####
# https://www.youtube.com/watch?v=co5V2YmFVEE
# https://github.com/Szwendacz99/Arch-install-encrypted-btrfs
##LUKS
# cryptsetup luksOpen /dev/sda2 cryptroot
# cryptsetup luksClose cryptroot
## Veracrypt
# cryptsetup --type tcrypt --veracrypt open /dev/sda1 my_decrypted_volume
# cryptsetup tcryptClose my_decrypted_volume
## Mounting
# mkdir /mnt/my_decrypted_volume
# mount /dev/mapper/my_decrypted_volume /mnt/my_decrypted_volume
# mkdir -p /mnt/arch; mount -t virtiofs arch /mnt/arch (QEMU FS)
## Password Change
# see key slots, max -8 i.e. max 8 passwords can be setup for each device
# cryptsetup luksDump /dev/sda2
# cryptsetup luksChangeKey /dev/sda2
# cryptsetup luksAddKey /dev/sda2 (Set New Password)
# cryptsetup luksRemoveKey /dev/sda2 (Remove old Password)
## Bootable Disk
# sudo /usr/bin/dd bs=4M if=./archlinux-2023.09.01-x86_64.iso of=/dev/sde conv=fsync oflag=direct status=progress
## Journalctl
# View logs from the current boot: journalctl -b (-u sshd Unit)
# View logs from a specific boot: journalctl -b -1
# View kernel logs: journalctl -k (-f follow, -n 10 lines)
# Filter priority (3 error) logs: journalctl -p crit (or -p 2)
# Timebased Filtering: journalctl --since "1 day ago" --until "2024-06-23"
# JSON output: journalctl -o json (verbose, short)
# Vacuum : journalctl --vacuum-time=2weeks (--vacuum-size=100M)
