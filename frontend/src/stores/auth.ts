import { defineStore } from "pinia";
import { ref, computed } from "vue";
import { authApi } from "../api/auth";
import type { User, LoginResponse } from "../types";

export const useAuthStore = defineStore("auth", () => {
  const token = ref<string>(localStorage.getItem("token") || "");
  const user = ref<User | null>(
    JSON.parse(localStorage.getItem("user") || "null")
  );

  const isAuthenticated = computed(() => !!token.value);

  function setAuth(newToken: string, newUser: User): void {
    token.value = newToken;
    user.value = newUser;
    localStorage.setItem("token", newToken);
    localStorage.setItem("user", JSON.stringify(newUser));
  }

  function clearAuth(): void {
    token.value = "";
    user.value = null;
    localStorage.removeItem("token");
    localStorage.removeItem("user");
  }

  async function login(
    username: string,
    password: string
  ): Promise<LoginResponse> {
    const response = await authApi.login(username, password);
    setAuth(response.token, response.user);
    return response;
  }

  function logout(): void {
    clearAuth();
  }

  return {
    token,
    user,
    isAuthenticated,
    login,
    logout,
    setAuth,
  };
});
