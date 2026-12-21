export function proxiedOrigin(origin: string | undefined, host: string | undefined, target: string): string | undefined {
  return origin === `http://${host}` ? new URL(target).origin : undefined;
}
