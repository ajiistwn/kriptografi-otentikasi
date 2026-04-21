import { useEffect, useState, useCallback } from "react"
import { LingkunganData } from "@/types/lingkungan-type"
import { useParams, useNavigate } from 'react-router-dom'; // Sudah benar
import { fetchLingkunganList } from "@/services/lingkungan-service"

const STORAGE_KEY = "active_lingkungan_id"

export function useLingkungan() {
  // Gunakan 'id' sesuai dengan nama parameter di rute
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [list, setList] = useState<LingkunganData[]>([])
  const [isLoading, setIsLoading] = useState(true)

  useEffect(() => {
    const load = async () => {
      try {
        const data = await fetchLingkunganList()
        setList(data)
        console.log("Lingkungan list loaded:", data)
        // Selalu sync localStorage dengan id dari URL
        if (id) localStorage.setItem(STORAGE_KEY, id) // Gunakan 'id'
      } catch (err) {
        console.error("Gagal load lingkungan:", err)
      } finally {
        setIsLoading(false)
      }
    }
    load()
  }, [id]) // Gunakan 'id'

  const switchLingkungan = useCallback(
    (newId: string) => {
      localStorage.setItem(STORAGE_KEY, newId)
      // Gunakan navigate dari react-router-dom
      navigate(`/lingkungan/${newId}/warga`) // Navigasi ke halaman warga setelah switch - gunakan 'newId'
    },
    [navigate] // Dependency array benar
  )

  // Gunakan 'id' untuk mencocokkan lingkungan aktif
  const activeLingkungan = list.find((l) => l.id === id) ?? null

  // Kembalikan 'id' sebagai activeId
  return { list, activeId: id, activeLingkungan, isLoading, switchLingkungan }
}