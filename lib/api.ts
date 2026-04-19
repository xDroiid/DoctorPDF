import { getToken, removeToken } from "./auth";

/**
 * A wrapper around fetch that automatically adds the Authorization header
 * and handles 401 Unauthorized responses by redirecting to login.
 */
export async function apiFetch(endpoint: string, options: RequestInit = {}) {
  const token = getToken();
  
  const headers: HeadersInit = {
    ...options.headers,
  };

  // Add the Authorization header if a token exists
  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }

  // Ensure JSON content type by default if there's a body and it's not FormData
  if (options.body && !(options.body instanceof FormData)) {
    headers["Content-Type"] = "application/json";
  }

  const response = await fetch(endpoint, {
    ...options,
    headers,
  });

  // Handle unauthorized responses globally
  if (response.status === 401) {
    removeToken();
    if (typeof window !== "undefined") {
      window.location.href = "/login";
    }
    throw new Error("Unauthorized");
  }

  return response;
}
