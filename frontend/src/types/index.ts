export interface User {
  id: string;
  username: string;
  role: string;
  is_first_login: boolean;
  created_at: string;
  updated_at: string;
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  user: User;
}

export interface Product {
  id: string;
  name: string;
  description: string;
  status: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateProductRequest {
  name: string;
  description?: string;
}

export interface UpdateProductRequest {
  name?: string;
  description?: string;
  status?: boolean;
}

export type CodeStatus = "unused" | "used" | "banned";

export interface Code {
  id: string;
  product_id: string;
  code: string;
  hwid?: string;
  status: CodeStatus;
  is_whitelist: boolean;
  note?: string;
  created_at: string;
  updated_at: string;
}

export interface GenerateCodesRequest {
  product_id: string;
  count: number;
  is_whitelist: boolean;
}

export interface UpdateCodeRequest {
  status?: string;
  is_whitelist?: boolean;
  note?: string;
  hwid?: string;
}

export interface VerifyRequest {
  encrypted_data: string;
}

export interface VerifyData {
  product_id: string;
  code: string;
  hwid: string;
}

export interface VerifyResponse {
  success: boolean;
  message: string;
}

export interface ApiResponse<T = unknown> {
  [key: string]: T;
}

export interface ApiError {
  error: string;
}
