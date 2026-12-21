export class ApiForbiddenError extends Error {
  constructor() {
    super("host or origin rejected");
    this.name = "ApiForbiddenError";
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