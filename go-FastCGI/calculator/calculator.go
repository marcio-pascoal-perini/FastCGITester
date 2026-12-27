/*

Windows:
========

go mod init calculator

go mod tidy

go build -ldflags="-s -w" -o calculator.exe calculator.go

.\calculator.exe

Linux:
======

go mod init calculator

go mod tidy

go build -o calculator.exe calculator.go

./calculator.exe

*/

package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/fcgi"
	"strconv"
)

var (
	host *string
	port *int
)

func add(w http.ResponseWriter, r *http.Request) {
	if http.MethodPost != r.Method {
		responseHTML(w, mainHTML("", "", "Method not allowed."), http.StatusMethodNotAllowed)
		return
	}
	number1, err := strconv.ParseFloat(r.FormValue("number1"), 64)
	if err != nil {
		number1 = 0
	}
	number2, err := strconv.ParseFloat(r.FormValue("number2"), 64)
	if err != nil {
		number2 = 0
	}
	responseHTML(w, mainHTML(number1, number2, number1+number2), http.StatusOK)
}

func divide(w http.ResponseWriter, r *http.Request) {
	if http.MethodPost != r.Method {
		responseHTML(w, mainHTML("", "", "Method not allowed."), http.StatusMethodNotAllowed)
		return
	}
	number1, err := strconv.ParseFloat(r.FormValue("number1"), 64)
	if err != nil {
		number1 = 0
	}
	number2, err := strconv.ParseFloat(r.FormValue("number2"), 64)
	if err != nil {
		number2 = 0
	}
	if number2 == 0 {
		responseHTML(w, mainHTML(number1, number2, "Division by zero."), http.StatusBadRequest)
		return
	}
	responseHTML(w, mainHTML(number1, number2, number1/number2), http.StatusOK)
}

func index(w http.ResponseWriter, r *http.Request) {
	responseHTML(w, mainHTML("", "", ""), http.StatusOK)
}

func main() {
	host = flag.String("host", "127.0.0.1", "Current host")
	port = flag.Int("port", 9000, "Port number")
	address := fmt.Sprintf("%s:%d", *host, *port)
	flag.Parse()
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Error starting the listener: %v\n", err)
	}
	defer listener.Close()
	log.Printf("FastCGI Calculator server running on %s...\n", address)
	http.HandleFunc("/", index)
	http.HandleFunc("/add", add)
	http.HandleFunc("/divide", divide)
	http.HandleFunc("/multiply", multiply)
	http.HandleFunc("/subtract", subtract)
	if err := fcgi.Serve(listener, nil); err != nil {
		log.Fatalf("FastCGI server error: %v\n", err)
	}
}

func mainHTML(number1 any, number2 any, result any) string {
	html := `
	<!DOCTYPE html>
	<html lang="en-US">
	<head>
		<meta charset="utf-8">
		<meta name="viewport" content="width=device-width, initial-scale=1">
		<title>Calculator</title>
		<style>
		*,
		*::before,
		*::after {
			box-sizing: border-box;
		}
		body {
			margin: 0;
			font-family: system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
			background-color: #f8f9fa;
			color: #212529;
			display: flex;
			align-items: center;
			justify-content: center;
			min-height: 100vh;
			padding: 1rem;
		}
		.card {
			background-color: #ffffff;
			border: 1px solid rgba(0, 0, 0, 0.125);
			border-radius: 0.375rem;
			box-shadow: 0 0.125rem 0.25rem rgba(0, 0, 0, 0.075);
			padding: 1.5rem;
			width: 100%%;
			max-width: 480px;
		}
		h3 {
			margin-top: 0;
			margin-bottom: 1.5rem;
			font-size: 1.75rem;
			font-weight: 500;
			text-align: center;
		}
		.input-group {
			display: flex;
			gap: 0.5rem;
			margin-bottom: 1rem;
		}
		.form-control {
			display: block;
			width: 100%%;
			padding: 0.375rem 0.75rem;
			font-size: 1rem;
			font-weight: 400;
			line-height: 1.5;
			color: #212529;
			background-color: #fff;
			background-clip: padding-box;
			border: 1px solid #ced4da;
			border-radius: 0.375rem;
			transition: border-color 0.15s ease-in-out, box-shadow 0.15s ease-in-out;
			font-family: inherit;
		}
		.form-control:focus {
			color: #212529;
			background-color: #fff;
			border-color: #86b7fe;
			outline: 0;
			box-shadow: 0 0 0 0.25rem rgba(13, 110, 253, 0.25);
		}
		textarea.form-control {
			resize: vertical;
		}
		.btn-group {
			display: flex;
			flex-wrap: wrap;
			gap: 0.5rem;
			margin-bottom: 1rem;
		}
		.btn {
			flex: 1 1 auto;
			display: inline-block;
			font-weight: 400;
			line-height: 1.5;
			color: #fff;
			text-align: center;
			text-decoration: none;
			vertical-align: middle;
			cursor: pointer;
			user-select: none;
			border: 1px solid transparent;
			padding: 0.375rem 0.75rem;
			font-size: 1rem;
			border-radius: 0.375rem;
			transition: background-color 0.15s ease-in-out, border-color 0.15s ease-in-out, box-shadow 0.15s ease-in-out;
		}
		.btn-primary {
			background-color: #0d6efd;
			border-color: #0d6efd;
		}
		.btn-primary:hover {
			background-color: #0b5ed7;
			border-color: #0a58ca;
		}
		.btn-primary:focus {
			box-shadow: 0 0 0 0.25rem rgba(49, 132, 253, 0.5);
		}
		.btn-secondary {
			background-color: #6c757d;
			border-color: #6c757d;
		}
		.btn-secondary:hover {
			background-color: #5c636a;
			border-color: #565e64;
		}
		.btn-secondary:focus {
			box-shadow: 0 0 0 0.25rem rgba(130, 138, 145, 0.5);
		}
		.btn-success {
			background-color: #198754;
			border-color: #198754;
		}
		.btn-success:hover {
			background-color: #157347;
			border-color: #146c43;
		}
		.btn-success:focus {
			box-shadow: 0 0 0 0.25rem rgba(60, 153, 110, 0.5);
		}
		.btn-danger {
			background-color: #dc3545;
			border-color: #dc3545;
		}
		.btn-danger:hover {
			background-color: #bb2d3b;
			border-color: #b02a37;
		}
		.btn-danger:focus {
			box-shadow: 0 0 0 0.25rem rgba(225, 83, 97, 0.5);
		}
		@media (max-width: 480px) {
			.input-group {
				flex-direction: column;
			}
			.btn-group {
				flex-direction: column;
			}
			.btn {
				width: 100%%;
			}
		}
		</style>
		<script>
		function getFavicon() {
		    let s = '';
			s += 'data:image/x-icon;base64,';
			s += 'AAABAAEAMDAAAAEAIACoJQAAFgAAACgAAAAwAAAAYAAAAAEAIAAAAAAAgCUAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
			s += 'Bmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVm';
			s += 'mf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf';
			s += '8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wUAAAAAAAAAAAAAAAAAAAAAXZfoT1+X6eZgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5';
			s += 'YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJ';
			s += 'fq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlfl+nmXZfo';
			s += 'TwAAAAAAAAAAX5fp5mCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY';
			s += '6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/X5fp5gAAAABmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v';
			s += '9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9g';
			s += 'mOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/';
			s += 'YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJ';
			s += 'jq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq';
			s += '+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY';
			s += '6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v/Z5vr/3ur6/26h6/';
			s += '9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/22g6//e6vr/2eb6/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9g';
			s += 'mOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v/e6fr//////+Pt+/9toOv/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/';
			s += 'baHr/+Pt+///////3ur6/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2Oa6v9jmur/Y5rq/2Oa6v9jmur/Y5';
			s += 'rq/2Oa6v9jmur/Y5rq/2Oa6v9jmur/Y5rq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq';
			s += '/2CY6v9toOv/4+37///////j7fv/baDr/2CY6v9gmOr/YJjq/2CY6v9toOv/4+37///////j7fv/bqHr/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/2eb5//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+/9nm';
			s += '+v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/baDr/+Pt+///////4+37/22h6/';
			s += '9gmOr/YJjq/22g6//j7fv//////+Pt+/9toOv/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/2Ob5//v8/v/7';
			s += '/P7/+/z+//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+/9nm+v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf';
			s += '8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/22g6//j7fv//////+Pt+/9toOv/baHr/+Pt+///////4+37/22h6/9gmOr/';
			s += 'YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2Oa6v9jmur/Y5rq/2Oa6v9jmur/Y5rq/2Oa6v9jmur/Y5';
			s += 'rq/2Oa6v9jmur/Y5rq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq';
			s += '/2CY6v9toOv/4+37///////j7fv/4+37///////j7fv/baHr/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY';
			s += '6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/baDr/+Pt+////////////+Pt+/';
			s += '9toOv/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9g';
			s += 'mOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmO';
			s += 'r/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/baHr/+Pt+////////////+Pt+/9toev/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/';
			s += 'YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJ';
			s += 'jq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9toOv/4+37';
			s += '///////j7fv/4+37///////j7fv/baHr/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ';
			s += '/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/22g6//j7fv//////+Pt+/9toOv/baDr/+Pt+///////4+37/26h6/';
			s += '9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2Oa6v9jmur/Y5rq/2Oa6v9jmur/Y5rq/2Oa6v9j';
			s += 'mur/Y5rq/2Oa6v9jmur/Y5rq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/baHr/+Pt+///////4+37/22h6/9gmOr/YJjq/22g6//j7fv//////+Pt+/9toev/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/';
			s += 'YJjq/2CY6v9gmOr/2eb6//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+/9nm+v9gmOr/YJ';
			s += 'jq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9toOv/4+37///////j7fv/baHr/2CY6v9gmOr/YJjq';
			s += '/2CY6v9toOv/4+37///////j7fv/baHr/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/2eb6//7+/v/+/v7//v7+//';
			s += '7+/v/+/v7//v7+//7+/v/+/v7//v7+//7+/v/+/v7//v7+/9nm+v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY';
			s += '6v9gmOr/YJjq/2CY6v/e6vr//////+Pt+/9toOv/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/baDr/+Pt+///////3ur6/2CY6v';
			s += '9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9g';
			s += 'mOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v/Z5vr/3un6/26h6/9gmO';
			s += 'r/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/22g6//e6fr/2eb6/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/';
			s += 'YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJ';
			s += 'fq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq';
			s += '/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY';
			s += '6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v';
			s += '9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9g';
			s += 'mOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/';
			s += 'YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJ';
			s += 'fq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq';
			s += '/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY';
			s += '6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v';
			s += '9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9g';
			s += 'mOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/';
			s += 'YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJ';
			s += 'jq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq';
			s += '/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY';
			s += '6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v';
			s += '9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVm';
			s += 'mf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v/Z5vr/2eb6/2CY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/';
			s += 'YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJ';
			s += 'jq/2CY6v9gmOr/YJjq/2CY6v/+/v7/+/z+/2Oa6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq';
			s += '/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v/+/v7/+/z+/2Oa';
			s += '6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v';
			s += '9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9g';
			s += 'mOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v/+/v7/+/z+/2Oa6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/';
			s += 'YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJ';
			s += 'jq/2CY6v/+/v7/+/z+/2Oa6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq';
			s += '/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+W';
			s += 'aZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/Y5rq/2Oa6v9jmur/Y5rq/2Oa6v/+/v7/+/3+/2ac6v9jmur/Y5rq/2Oa';
			s += '6v9jmur/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2Oa6v9jmur/Y5rq/2Oa6v9jmur/Y5rq/2Oa6v';
			s += '9jmur/Y5rq/2Oa6v9jmur/Y5rq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v/Z';
			s += '5vr/+/z+//v8/v/7/P7/+/z+//v8/v/+/v7//v7+//v9/v/7/P7/+/z+//v8/v/7/P7/2eb6/2CY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/YJjq/2CY6v9gmOr/2eb6//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+//v8/v/7/P7/+/z+/9nm+v9gmOr/';
			s += 'YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v/Z5vr//v7+//7+/v/+/v7//v7+//7+/v/+/v7//v';
			s += '7+//7+/v/+/v7//v7+//7+/v/+/v7/2eb6/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/2eb6//7+/v/+/v7//v7+';
			s += '//7+/v/+/v7//v7+//7+/v/+/v7//v7+//7+/v/+/v7//v7+/9nm+v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+W';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v/+/v7/+/z+/2Oa6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY';
			s += '6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v';
			s += '9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9g';
			s += 'mOr/YJjq/2CY6v/+/v7/+/z+/2Oa6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/';
			s += 'YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v/+/v7/+/z+/2Oa6v9gmOr/YJ';
			s += 'jq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq';
			s += '/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v/+/v7/+/z+/2Oa6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY';
			s += '6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v';
			s += '9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v/+';
			s += '/v7/+/z+/2Oa6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8F';
			s += 'YJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v/Z5vr/2eb6/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJ';
			s += 'jq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq';
			s += '/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY';
			s += '6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v';
			s += '9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9g';
			s += 'mOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmO';
			s += 'r/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wVmmf8FYJfq+WCY6v9gmOr/';
			s += 'YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJ';
			s += 'jq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq';
			s += '/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJfq+WaZ/wUAAAAAX5fp5mCY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2';
			s += 'CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY';
			s += '6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/YJjq/2CY6v9gmOr/X5fp5gAAAA';
			s += 'AAAAAAXZfoT1+X6eZgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlg';
			s += 'l+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+';
			s += 'r5YJfq+WCX6vlgl+r5YJfq+WCX6vlgl+r5YJfq+WCX6vlfl+nmXZfoTwAAAAAAAAAAAAAAAAAAAABmmf8FZpn/BWaZ/wVmmf8F';
			s += 'Zpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZp';
			s += 'n/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/BWaZ/wVmmf8FZpn/';
			s += 'BWaZ/wUAAAAAAAAAAAAAAADgAAAAAAcAAIAAAAAAAQAAgAAAAAABAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
			s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
			s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
			s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
			s += 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA';
			s += 'AAAAAAAAAAAACAAAAAAAEAAIAAAAAAAQAA4AAAAAAHAAA=';
            return s;			
		}	
		function setFavicon() {
		    let type = 'image/x-icon'
			let link = document.querySelector('link[rel~="icon"]');
			if (!link) {
				link = document.createElement('link');
				link.rel = 'icon';
				document.head.appendChild(link);
			}
			link.type = type;
			link.href = getFavicon();
		}			
		</script>
	</head>
	<body>
		<script>setFavicon();</script>
		<div class="card">
			<h3>Calculator</h3>
			<form id="mainForm" name="mainForm" method="POST">
				<div class="input-group">
					<input id="number1" name="number1" type="text" class="form-control" value="%v" placeholder="Number 1">
					<input id="number2" name="number2" type="text" class="form-control" value="%v" placeholder="Number 2">
				</div>
				<div class="btn-group">
					<input id="submit1" name="submit1" type="submit" class="btn btn-primary" value="Add" formaction="/add">
					<input id="submit2" name="submit2" type="submit" class="btn btn-secondary" value="Divide" formaction="/divide">
					<input id="submit3" name="submit3" type="submit" class="btn btn-success" value="Multiply" formaction="/multiply">
					<input id="submit4" name="submit4" type="submit" class="btn btn-danger" value="Subtract" formaction="/subtract">
				</div>
			</form>
			<textarea id="result" name="result" class="form-control" rows="5" minlength="50">%v</textarea>
		</div>
	</body>
	</html>
	`
	return fmt.Sprintf(html, number1, number2, result)
}

func multiply(w http.ResponseWriter, r *http.Request) {
	if http.MethodPost != r.Method {
		responseHTML(w, mainHTML("", "", "Method not allowed."), http.StatusMethodNotAllowed)
		return
	}
	number1, err := strconv.ParseFloat(r.FormValue("number1"), 64)
	if err != nil {
		number1 = 0
	}
	number2, err := strconv.ParseFloat(r.FormValue("number2"), 64)
	if err != nil {
		number2 = 0
	}
	responseHTML(w, mainHTML(number1, number2, number1*number2), http.StatusOK)
}

func responseHTML(w http.ResponseWriter, html string, statusCode int64) {
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "*")
	w.Header().Set("Access-Control-Allow-Methods", "*")
	w.WriteHeader(int(statusCode))
	w.Write([]byte(html))
}

func responseText(w http.ResponseWriter, text string, statusCode int64) {
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "*")
	w.Header().Set("Access-Control-Allow-Methods", "*")
	w.WriteHeader(int(statusCode))
	w.Write([]byte(text))
}

func subtract(w http.ResponseWriter, r *http.Request) {
	if http.MethodPost != r.Method {
		responseHTML(w, mainHTML("", "", "Method not allowed."), http.StatusMethodNotAllowed)
		return
	}
	number1, err := strconv.ParseFloat(r.FormValue("number1"), 64)
	if err != nil {
		number1 = 0
	}
	number2, err := strconv.ParseFloat(r.FormValue("number2"), 64)
	if err != nil {
		number2 = 0
	}
	responseHTML(w, mainHTML(number1, number2, number1-number2), http.StatusOK)
}
