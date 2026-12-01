/** E2E: scheduled maintenance window that stays in the future relative to test runtime. */
export function e2eScheduledMaintenanceWindow(): {
  scheduledFor: string;
  scheduledUntil: string;
  localStart: Date;
} {
  const localStart = new Date();
  localStart.setDate(localStart.getDate() + 2);
  localStart.setHours(10, 0, 0, 0);
  const localEnd = new Date(localStart);
  localEnd.setHours(14, 0, 0, 0);
  return {
    scheduledFor: localStart.toISOString(),
    scheduledUntil: localEnd.toISOString(),
    localStart,
  };
}
