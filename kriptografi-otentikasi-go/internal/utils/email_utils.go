package utils

import "fmt"

func OTPEmailTemplate(otp, action string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html lang="id">
<head>
	<meta charset="UTF-8">
	<title>Demo Kriptografi OTP - %s</title>
</head>
<body style="margin:0; padding:0; background-color:#f0f9ff; font-family:Arial, Helvetica, sans-serif;">
	<table width="100%%" cellpadding="0" cellspacing="0">
		<tr>
			<td align="center" style="padding: 24px;">
				<table width="600" cellpadding="0" cellspacing="0" style="background:#ffffff; border-radius:8px; padding:24px; box-shadow: 0 4px 6px rgba(0,0,0,0.1);">
					
					<tr>
						<td>
							<div style="text-align:center; margin-bottom:24px;">
								<h1 style="margin-top:0; color:#0369a1; font-size:28px;">
									🔐 Demo Kriptografi OTP
								</h1>
								<p style="color:#1e40af; font-weight:bold; margin:0;">
									Mata Kuliah Kriptografi - %s
								</p>
							</div>

							<p style="color:#1e3a8a; font-size:16px; margin-bottom:16px;">
								Kepada Mahasiswa/Mahasiswi,
							</p>

							<p style="color:#374151; line-height:1.6;">
								Ini adalah demo sistem autentikasi dua faktor (2FA) berbasis kriptografi untuk keperluan pembelajaran mata kuliah Kriptografi. 
								Untuk melanjutkan proses %s, silakan gunakan kode OTP berikut:
							</p>

							<div style="
								margin: 32px 0;
								padding: 20px;
								background: linear-gradient(135deg, #dbeafe, #bfdbfe);
								border-radius: 12px;
								text-align: center;
								font-size: 32px;
								font-weight: bold;
								letter-spacing: 8px;
								color: #1e3a8a;
								border: 2px dashed #3b82f6;
								box-shadow: inset 0 0 10px rgba(59, 130, 246, 0.3);
							">
								%s
							</div>

							<div style="background-color:#eff6ff; padding:16px; border-radius:8px; margin:20px 0; border-left:4px solid #3b82f6;">
								<p style="margin:0; color:#1e40af; font-weight:bold;">
									Informasi Keamanan:
								</p>
								<ul style="margin:8px 0 0 0; color:#374151; padding-left:20px;">
									<li>Kode ini dihasilkan menggunakan algoritma kriptografi</li>
									<li>Masa berlaku kode: <strong>30 detik</strong></li>
									<li>Kode hanya bisa digunakan <strong>sekali saja</strong></li>
								</ul>
							</div>

							<p style="color:#374151; line-height:1.6;">
								Demikian demo ini disajikan sebagai bagian dari pembelajaran konsep autentikasi berbasis kriptografi.
								Jika ini bukan Anda atau tidak merasa melakukan %s, silakan abaikan email ini.
							</p>

							<hr style="border:none; border-top:1px solid #e5e7eb; margin:32px 0;" />

							<div style="text-align:center; margin-top:24px;">
								<p style="font-size:14px; color:#6b7280; margin-bottom:8px;">
									Email ini merupakan bagian dari demo pembelajaran
								</p>
								<p style="font-size:12px; color:#9ca3af; margin:0;">
									Demo Sistem Autentikasi Dua Faktor Berbasis Kriptografi<br>
									Mata Kuliah Kriptografi - Universitas Anda
								</p>
							</div>
						</td>
					</tr>

				</table>
			</td>
		</tr>
	</table>
</body>
</html>
`, action, action, action, otp, action)
}
