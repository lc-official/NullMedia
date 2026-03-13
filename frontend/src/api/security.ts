import api from './index'
import type { VerifyResponse, ApiResponse } from '@/types'

export const securityApi = {
  getPublicKey(): Promise<{ public_key: string }> {
    return api.get<{ public_key: string }>('/security/public-key')
  },

  async verify(productId: string, code: string, hwid: string): Promise<VerifyResponse> {
    const publicKeyResp = await this.getPublicKey()
    const publicKey = publicKeyResp.public_key

    const JSEncrypt = (await import('jsencrypt')).default
    const encrypt = new JSEncrypt()
    encrypt.setPublicKey(publicKey)

    const data = JSON.stringify({
      product_id: productId,
      code,
      hwid
    })

    const encrypted = encrypt.encrypt(data)
    if (!encrypted) {
      throw new Error('Failed to encrypt data')
    }
    
    return api.post<VerifyResponse>('/security/verify', {
      encrypted_data: encrypted
    })
  }
}
