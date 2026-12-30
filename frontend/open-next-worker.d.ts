// The Cloudflare build generates this module. Keep ordinary CI type checks
// independent of whether that build has already run on this machine.
declare module "*.open-next/worker.js" {
  const handler: unknown;
  export default handler;
}
