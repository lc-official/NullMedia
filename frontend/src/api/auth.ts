import api from "./index";
import type { LoginRequest, LoginResponse, ApiResponse, User } from "@/types";

export const authApi = {
  login(username: string, password: string): Promise<LoginResponse> {
    return api.post<LoginResponse>("/auth/login", {
      username,
      password,
    } as LoginRequest);
  },

  getProfile(): Promise<ApiResponse> {
    return api.get<ApiResponse>("/auth/profile");
  },

  updateUser(data: { username: string; password: string }): Promise<User> {
    return api.post<User>("/auth/update", data);
  },
};
