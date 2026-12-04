/** Playwright init-script payloads for per-kind GetVRChatConfigDiskUsage mocks. */

export type DiskUsageDto = {
  resolvedPath: string;
  directoryBytes: number;
  limitBytes?: number;
  volumeTotalBytes: number;
  volumeFreeBytes: number;
  error?: string;
};

export type DiskUsageKindMock = { dto: DiskUsageDto } | { reject: string };

export type DiskUsageOverrideOptions = {
  delayMs?: number;
  cache?: DiskUsageKindMock;
  picture?: DiskUsageKindMock;
};

export const DISK_USAGE_MOCK_NORMAL: {
  cache: DiskUsageDto;
  picture: DiskUsageDto;
} = {
  cache: {
    resolvedPath: "C:\\VRChat\\Cache-WindowsPlayer",
    directoryBytes: 12_400_000_000,
    limitBytes: 30_000_000_000,
    volumeTotalBytes: 500_000_000_000,
    volumeFreeBytes: 142_000_000_000,
  },
  picture: {
    resolvedPath: "C:\\Pictures\\VRChat",
    directoryBytes: 8_200_000_000,
    volumeTotalBytes: 500_000_000_000,
    volumeFreeBytes: 142_000_000_000,
  },
};

/** Cache limit 100%; drive 96% used (danger). */
export const DISK_USAGE_MOCK_CACHE_LIMIT_100: {
  cache: DiskUsageDto;
  picture: DiskUsageDto;
} = {
  cache: {
    resolvedPath: "C:\\VRChat\\Cache-WindowsPlayer",
    directoryBytes: 30_000_000_000,
    limitBytes: 30_000_000_000,
    volumeTotalBytes: 100_000_000_000,
    volumeFreeBytes: 20_000_000_000,
  },
  picture: {
    resolvedPath: "C:\\Pictures\\VRChat",
    directoryBytes: 8_200_000_000,
    volumeTotalBytes: 100_000_000_000,
    volumeFreeBytes: 20_000_000_000,
  },
};

/** Drive 92% used (warning band 90–94%). */
export const DISK_USAGE_MOCK_DRIVE_WARNING: {
  cache: DiskUsageDto;
  picture: DiskUsageDto;
} = {
  cache: {
    resolvedPath: "C:\\VRChat\\Cache-WindowsPlayer",
    directoryBytes: 10_000_000_000,
    limitBytes: 30_000_000_000,
    volumeTotalBytes: 100_000_000_000,
    volumeFreeBytes: 8_000_000_000,
  },
  picture: {
    resolvedPath: "C:\\Pictures\\VRChat",
    directoryBytes: 8_200_000_000,
    volumeTotalBytes: 100_000_000_000,
    volumeFreeBytes: 8_000_000_000,
  },
};

/** Drive 96% used (danger >= 95%). */
export const DISK_USAGE_MOCK_ERROR: {
  cache: DiskUsageDto;
  picture: DiskUsageDto;
} = {
  cache: {
    resolvedPath: "C:\\VRChat\\Cache-WindowsPlayer",
    directoryBytes: 0,
    limitBytes: 30_000_000_000,
    volumeTotalBytes: 0,
    volumeFreeBytes: 0,
    error: "disk usage path does not exist",
  },
  picture: {
    resolvedPath: "C:\\Pictures\\VRChat",
    directoryBytes: 0,
    volumeTotalBytes: 0,
    volumeFreeBytes: 0,
    error: "disk usage path does not exist",
  },
};

export const DISK_USAGE_MOCK_DRIVE_DANGER: {
  cache: DiskUsageDto;
  picture: DiskUsageDto;
} = {
  cache: {
    resolvedPath: "C:\\VRChat\\Cache-WindowsPlayer",
    directoryBytes: 10_000_000_000,
    limitBytes: 30_000_000_000,
    volumeTotalBytes: 100_000_000_000,
    volumeFreeBytes: 4_000_000_000,
  },
  picture: {
    resolvedPath: "C:\\Pictures\\VRChat",
    directoryBytes: 8_200_000_000,
    volumeTotalBytes: 100_000_000_000,
    volumeFreeBytes: 4_000_000_000,
  },
};

export function getDiskUsageOverrideScript(
  options: DiskUsageOverrideOptions,
): string {
  return `
    (function () {
      var app = window.go && window.go.wailsapp && window.go.wailsapp.App;
      if (!app) return;
      var opts = ${JSON.stringify(options)};
      function resolveKind(kind) {
        var entry = kind === "cache" ? opts.cache : opts.picture;
        return new Promise(function (resolve, reject) {
          var run = function () {
            if (!entry) {
              reject(new Error("disk usage mock missing for kind: " + kind));
              return;
            }
            if (entry.reject) {
              reject(new Error(entry.reject));
              return;
            }
            var dto = Object.assign({}, entry.dto);
            if (kind !== "cache") {
              delete dto.limitBytes;
            }
            resolve(dto);
          };
          if (opts.delayMs && opts.delayMs > 0) setTimeout(run, opts.delayMs);
          else run();
        });
      }
      app.GetVRChatConfigDiskUsage = function (kind) {
        return resolveKind(kind);
      };
    })();
  `;
}

/** Per-kind mocks for both cache and picture in one init script. */
export function getDiskUsagePairOverrideScript(
  pair: { cache: DiskUsageDto; picture: DiskUsageDto },
  delayMs = 0,
): string {
  return getDiskUsageOverrideScript({
    delayMs,
    cache: { dto: pair.cache },
    picture: { dto: pair.picture },
  });
}
