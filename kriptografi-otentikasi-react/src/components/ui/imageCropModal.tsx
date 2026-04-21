"use client"

import { useState } from "react"
import Cropper from "react-easy-crop"
import { getCroppedImg } from "@/lib/cropImages"
import { Button } from "@/components/ui/button"

export function ImageCropModal({
  image,
  onComplete,
  onClose,
}: {
  image: string
  onComplete: (file: File) => void
  onClose: () => void
}) {
  const [crop, setCrop] = useState({ x: 0, y: 0 })
  const [zoom, setZoom] = useState(1)
  const [croppedArea, setCroppedArea] = useState<any>(null)

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70">
      <div className="bg-background w-[90vw] max-w-md rounded-xl p-4">
        <div className="relative h-[300px] overflow-hidden rounded-lg">
          <Cropper
            image={image}
            crop={crop}
            zoom={zoom}
            aspect={1}
            onCropChange={setCrop}
            onZoomChange={setZoom}
            onCropComplete={(_, area) => setCroppedArea(area)}
          />
        </div>

        <div className="mt-4 flex justify-end gap-2">
          <Button variant="outline" onClick={onClose}>
            Batal
          </Button>
          <Button
            onClick={async () => {
              const file = await getCroppedImg(image, croppedArea)
              onComplete(file)
            }}
          >
            Simpan
          </Button>
        </div>
      </div>
    </div>
  )
}
