interface ImportMetaEnv {
  readonly PUBLIC_TURNSTILE_SITEKEY?: string;
  readonly PUBLIC_PLAUSIBLE_SRC?: string;
  readonly PUBLIC_PLAUSIBLE_DOMAIN?: string;
  readonly PUBLIC_LEGAL_ADDRESS?: string;
  readonly PUBLIC_LEGAL_SIRET?: string;
  readonly PUBLIC_LEGAL_PHONE?: string;
  readonly PUBLIC_LEGAL_HOST_NAME?: string;
  readonly PUBLIC_LEGAL_HOST_ADDRESS?: string;
  readonly PUBLIC_LEGAL_HOST_PHONE?: string;
  /** "1": palette switcher in a local build (always on in `pnpm dev`, never in a release). */
  readonly PUBLIC_PALETTE_LAB?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
