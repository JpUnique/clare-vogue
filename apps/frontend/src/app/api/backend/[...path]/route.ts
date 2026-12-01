import type { NextRequest } from "next/server";

type RouteContext = { params: Promise<{ path: string[] }> };

async function forward(request: NextRequest, { params }: RouteContext) {
  const backendBase = process.env.BACKEND_PUBLIC_URL ??
    (process.env.NODE_ENV === "development" ? "http://localhost:5001" : undefined);
  if (!backendBase) {
    return Response.json({ message: "Backend URL is not configured." }, { status: 503 });
  }

  const { path } = await params;
  const target = new URL(
    `${path.map(encodeURIComponent).join("/")}${request.nextUrl.search}`,
    `${backendBase.replace(/\/+$/, "")}/`,
  );
  const headers = new Headers(request.headers);
  for (const header of ["host", "connection", "content-length", "origin", "referer"]) {
    headers.delete(header);
  }

  let upstream: Response;
  try {
    upstream = await fetch(target, {
      method: request.method,
      headers,
      body: request.method === "GET" || request.method === "HEAD" ? undefined : await request.arrayBuffer(),
      cache: "no-store",
      redirect: "manual",
    });
  } catch {
    return Response.json({ message: "Backend is unavailable." }, { status: 502 });
  }

  const responseHeaders = new Headers(upstream.headers);
  const getSetCookie = (upstream.headers as Headers & { getSetCookie?: () => string[] }).getSetCookie;
  const cookies = getSetCookie?.call(upstream.headers) ?? [];
  if (cookies.length > 0) {
    responseHeaders.delete("set-cookie");
    for (const cookie of cookies) responseHeaders.append("set-cookie", cookie);
  }
  responseHeaders.set("cache-control", "no-store");

  return new Response(upstream.body, {
    status: upstream.status,
    statusText: upstream.statusText,
    headers: responseHeaders,
  });
}

export const GET = forward;
export const POST = forward;
export const PUT = forward;
export const PATCH = forward;
export const DELETE = forward;
