import { handleRegister } from '@/server/bff/auth-handlers';
import { getBffDeps } from '@/server/bff/bff-deps';

export const dynamic = 'force-dynamic';
export const runtime = 'nodejs';

export const POST = (request: Request) => handleRegister(request, getBffDeps());
