package handlers

import (
	"fmt"
	"net/http"
)

func UploadPageHandler(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html lang="id">
	<head>
		<meta charset="UTF-8">
		<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<title>Upload File</title>
		<style>
			* {
				box-sizing: border-box;
			}

			body {
				margin: 0;
				font-family: Arial, Helvetica, sans-serif;
				background: #f4f7fb;
				color: #1f2937;
				min-height: 100vh;
				display: flex;
				align-items: center;
				justify-content: center;
				padding: 24px;
			}

			.card {
				width: 100%;
				max-width: 420px;
				background: #ffffff;
				border-radius: 18px;
				box-shadow: 0 10px 30px rgba(0, 0, 0, 0.08);
				padding: 32px;
				border: 1px solid #e5e7eb;
			}

			.title {
				margin: 0 0 8px;
				font-size: 26px;
				font-weight: 700;
				text-align: center;
			}

			.subtitle {
				margin: 0 0 24px;
				text-align: center;
				color: #6b7280;
				font-size: 14px;
				line-height: 1.5;
			}

			.upload-box {
				border: 2px dashed #cbd5e1;
				border-radius: 14px;
				padding: 22px;
				background: #f8fafc;
				text-align: center;
				transition: 0.2s ease;
			}

			.upload-box:hover {
				border-color: #94a3b8;
				background: #f1f5f9;
			}

			input[type="file"] {
				width: 100%;
				padding: 10px;
				font-size: 14px;
				color: #374151;
				background: #fff;
				border-radius: 10px;
				border: 1px solid #d1d5db;
				cursor: pointer;
			}

			.button {
				margin-top: 18px;
				width: 100%;
				padding: 12px 16px;
				border: none;
				border-radius: 10px;
				background: #2563eb;
				color: white;
				font-size: 15px;
				font-weight: 600;
				cursor: pointer;
				transition: 0.2s ease;
			}

			.button:hover {
				background: #1d4ed8;
			}

			.note {
				margin-top: 14px;
				font-size: 12px;
				color: #6b7280;
				text-align: center;
			}
		</style>
	</head>
	<body>
		<div class="card">
			<h2 class="title">Upload File</h2>
			<p class="subtitle">Pilih file lalu klik upload untuk mengirim ke server.</p>

			<form action="/upload" method="post" enctype="multipart/form-data">
				<div class="upload-box">
					<input type="file" name="file">
				</div>
				<button class="button" type="submit">Upload File</button>
			</form>

			<div class="note">Format yang didukung mengikuti validasi di server.</div>
		</div>
	</body>
	</html>
	`
	fmt.Fprint(w, html)
}
