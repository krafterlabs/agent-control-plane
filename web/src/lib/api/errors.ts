export class ApiTokenRejectedError extends Error {
  constructor() {
    super("token or host rejected");
    this.name = "ApiTokenRejectedError";
  }
}

export class ApiUnavailableError extends Error {
  constructor(detail?: string) {
    super(detail || "unavailable");
    this.name = "ApiUnavailableError";
  }
}

export class ApiParseError extends Error {
  constructor() {
    super("response parse failed");
    this.name = "ApiParseError";
  }
}