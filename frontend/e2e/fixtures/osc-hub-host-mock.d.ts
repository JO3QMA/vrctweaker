export interface OscHubHostMockHelpers {
  oscHubHostIsValid: (host: string) => boolean;
  oscHubHostIsLoopback: (host: string) => boolean;
}

export declare function createOscHubHostMockHelpers(): OscHubHostMockHelpers;
