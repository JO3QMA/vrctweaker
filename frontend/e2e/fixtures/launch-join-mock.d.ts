export interface LaunchJoinFieldsMock {
  joinWorldId: string;
  instanceId: string;
  instanceType: string;
  instanceRegion: string;
  instanceOwnerId: string;
  groupAccessType: string;
}

export interface LaunchJoinMockHelpers {
  validateLaunchJoinFields: (
    dto: Partial<LaunchJoinFieldsMock> | null | undefined,
  ) => string | null;
  buildLaunchJoinURL: (
    dto: Partial<LaunchJoinFieldsMock> | null | undefined,
  ) => string;
  parseLaunchJoinLocation: (location: string) => LaunchJoinFieldsMock;
  parseLaunchJoinInput: (raw: string) => LaunchJoinFieldsMock;
  isLaunchURLToken: (tok: string) => boolean;
  tokenizeLaunchArgs: (text: string) => string[];
  omitLaunchURLTokensFromCustom: (custom: string) => string;
}

export declare function createLaunchJoinMockHelpers(): LaunchJoinMockHelpers;
