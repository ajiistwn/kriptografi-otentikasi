import { useState } from "react"
import { createIuran, updateIuran } from "@/lib/api/iuran-admin"
import type {
  CreateIuranPayload,
  UpdateIuranPayload,
} from "@/lib/api/iuran-admin"

export function useIuran() {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const submitIuran = async (
    data: CreateIuranPayload | UpdateIuranPayload,
    isEdit?: boolean
  ) => {
    setLoading(true)
    setError(null)

    try {
      if (isEdit && "id" in data) {
        await updateIuran(data.id, data)
      } else {
        await createIuran(data as CreateIuranPayload)
      }
    } catch (err) {
      console.error(err)
      setError("Gagal menyimpan iuran")
      throw err
    } finally {
      setLoading(false)
    }
  }

  return {
    submitIuran,
    loading,
    error,
  }
}
