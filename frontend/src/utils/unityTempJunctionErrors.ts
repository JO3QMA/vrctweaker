/**
 * Must stay in sync with MsgUnityTemp* in internal/usecase/unity_temp_junction.go.
 * Go sentinel Error() strings are matched exactly.
 */
export const UnityTempJunctionErr = {
  UNSUPPORTED: "unity temp junction unsupported",
  VRCHAT_RUNNING: "unity temp vrchat is running",
  CACHE_UNSET: "unity temp cache directory unset",
  SAME_DRIVE: "unity temp same drive",
  NOT_JUNCTION: "unity temp is not a junction",
  UNSAFE_PATH: "unity temp path is unsafe",
  FAILED: "unity temp junction failed",
  RESTORE_FAILED: "unity temp restore failed",
} as const;
