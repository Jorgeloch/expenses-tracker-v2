import { getBffDeps } from '@/server/bff/bff-deps';
import { handleCoreProxy } from '@/server/bff/core-proxy';

export const dynamic = 'force-dynamic';
export const runtime = 'nodejs';

type Context = { params: Promise<{ path: string[] }> };

const proxy = async (request: Request, { params }: Context) =>
  handleCoreProxy(request, (await params).path, getBffDeps());

export const GET = proxy;
export const POST = proxy;
export const PUT = proxy;
export const PATCH = proxy;
export const DELETE = proxy;
