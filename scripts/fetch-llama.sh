#!/bin/sh
set -e
TAG=b13683
platform=${1:-darwin-arm64}
case $platform in
darwin-arm64)
	SHA256=6883f442716abeedd0aedb4cf896a27d2ac20d01a5c0b2acd3bfa02104e240c7
	URL=https://github.com/ggml-org/llama.cpp/releases/download/$TAG/llama-$TAG-bin-macos-arm64.tar.gz ;;
windows-amd64)
	mingw=x86_64-w64-mingw32
	SHA256=1ead5466700663b7229ec90b5634e68352a88eb206726462352778610ce95f3a
	URL=https://github.com/ggml-org/llama.cpp/releases/download/$TAG/llama-$TAG-bin-win-vulkan-x64.zip ;;
windows-arm64)
	mingw=aarch64-w64-mingw32
	SHA256=cf0e1acc32e0330aad8a882c70f50fdf05a69eccdf5cd9f84d41d881fa1623ba
	URL=https://github.com/ggml-org/llama.cpp/releases/download/$TAG/llama-$TAG-bin-win-vulkan-arm64.zip ;;
linux-amd64)
	SHA256=73d78f3a5e5808b915a7e66f33e19a928196e54f0a74067049f5a9d4e27aaacc
	URL=https://github.com/ggml-org/llama.cpp/releases/download/$TAG/llama-$TAG-bin-ubuntu-vulkan-x64.tar.gz ;;
linux-arm64)
	SHA256=461c6df93e337052a27404f8f9a366075e4003db1f0175004668cca055edb7f2
	URL=https://github.com/ggml-org/llama.cpp/releases/download/$TAG/llama-$TAG-bin-ubuntu-vulkan-arm64.tar.gz ;;
*)
	echo "unknown platform $platform" >&2
	exit 2 ;;
esac

cd "$(dirname "$0")/.."
res=app/resources/$platform
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "downloading llama.cpp $TAG for $platform"
curl -fL --progress-bar -o "$tmp/llama" "$URL"
echo "$SHA256  $tmp/llama" | sha256sum --strict -c -
mkdir "$tmp/x"
mkdir -p "$res/bin" "$res/licenses"
fetched="$res/llama.files"
if [ -f "$fetched" ]; then
	while read -r f; do rm -f "$res/bin/$f"; done <"$fetched"
fi

if [ "${platform%-*}" = linux ]; then
	tar -xzf "$tmp/llama" -C "$tmp/x"
	src="$tmp/x/llama-$TAG"
	need="llama-server"
	todo="llama-server"
	while [ -n "$todo" ]; do
		next=""
		for f in $todo; do
			readelf -d "$src/$f" >"$tmp/needed"
			for lib in $(sed -n 's/.*(NEEDED).*\[\(.*\)\]/\1/p' "$tmp/needed"); do
				[ -e "$src/$lib" ] || continue
				case " $need " in *" $lib "*) ;; *) need="$need $lib"; next="$next $lib" ;; esac
			done
		done
		todo=$next
	done
	for f in "$src"/libggml-cpu-*.so "$src"/libggml-vulkan.so; do
		need="$need $(basename "$f")"
	done
	for f in $need; do
		cp -L "$src/$f" "$res/bin/"
	done
elif [ "${platform%-*}" = windows ]; then
	unzip -q "$tmp/llama" -d "$tmp/x"
	src="$tmp/x"
	objdump=$(command -v "$mingw-objdump" || command -v objdump) || {
		echo "needs mingw-w64's objdump" >&2
		exit 1
	}
	need="llama-server.exe"
	todo="llama-server.exe"
	while [ -n "$todo" ]; do
		next=""
		for f in $todo; do
			"$objdump" -p "$src/$f" >"$tmp/imports"
			for lib in $(awk '/DLL Name/{print $3}' "$tmp/imports"); do
				[ -f "$src/$lib" ] || continue
				case " $need " in *" $lib "*) ;; *) need="$need $lib"; next="$next $lib" ;; esac
			done
		done
		todo=$next
	done
	for f in "$src"/ggml-cpu*.dll "$src"/ggml-vulkan.dll; do
		need="$need $(basename "$f")"
	done
	for f in $need; do
		cp "$src/$f" "$res/bin/"
	done
else
	tar -xzf "$tmp/llama" -C "$tmp/x"
	src="$tmp/x/llama-$TAG"
	need="llama-server"
	todo="llama-server"
	while [ -n "$todo" ]; do
		next=""
		for f in $todo; do
			for lib in $(otool -L "$src/$f" | awk '/@rpath\//{sub("@rpath/", "", $1); print $1}'); do
				case " $need " in *" $lib "*) ;; *) need="$need $lib"; next="$next $lib" ;; esac
			done
		done
		todo=$next
	done
	for f in $need; do
		cp "$src/$f" "$res/bin/"
		xattr -c "$res/bin/$f"
	done
fi
printf '%s\n' $need >"$fetched"
scripts/package-licenses.sh "$platform"
echo "put $(echo $need | wc -w | tr -d ' ') files in $res/bin"
