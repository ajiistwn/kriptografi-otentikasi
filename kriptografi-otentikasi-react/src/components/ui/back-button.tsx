import { useNavigate } from 'react-router-dom'
import { Button, type ButtonProps } from './button'

export function BackButton({ variant = 'outline', children = 'Go Back', ...props }: ButtonProps) {
  const navigate = useNavigate()
  return (
    <Button variant={variant} onClick={() => navigate(-1)} {...props}>
      {children}
    </Button>
  )
}
