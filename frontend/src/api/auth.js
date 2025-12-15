import { apiClient } from "./client";

export async function signIn({ email, password }) {
  return apiClient.post("/auth/signin", { email, password });
}

export async function signUp({ name, email, password }) {
  return apiClient.post("/auth/signup", { name, email, password });
}

export async function getCurrentUser({ email, token }) {
  return apiClient.get(`/users?email=${encodeURIComponent(email)}`, { token });
}
