/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_IAM_ISSUER: string
  readonly VITE_IAM_CLIENT_ID: string
  readonly VITE_API_URL: string
  readonly VITE_API_AUDIENCE: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
