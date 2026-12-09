// Legal identity for the legal notice. Read from build-time variables (polynux.env)
// so personal details such as the home address stay out of git.
// A missing value is null and renders as a visible "to be completed" marker that
// scripts/build.sh refuses to ship unless ALLOW_INCOMPLETE_LEGAL=1.
const value = (s: string | undefined): string | null => (s && s.trim() !== "" ? s.trim() : null);

export const legalIdentity = {
  address: value(import.meta.env.PUBLIC_LEGAL_ADDRESS),
  siret: value(import.meta.env.PUBLIC_LEGAL_SIRET),
  phone: value(import.meta.env.PUBLIC_LEGAL_PHONE),
  hostName: value(import.meta.env.PUBLIC_LEGAL_HOST_NAME),
  hostAddress: value(import.meta.env.PUBLIC_LEGAL_HOST_ADDRESS),
  hostPhone: value(import.meta.env.PUBLIC_LEGAL_HOST_PHONE),
} as const;
