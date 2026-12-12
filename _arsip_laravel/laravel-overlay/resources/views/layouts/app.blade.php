<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>@yield('title', 'VERA') · VERA</title>
    <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="bg-stone-50 text-stone-800 min-h-screen">
<header class="bg-white border-b border-stone-200">
    <div class="max-w-6xl mx-auto px-4 py-3 flex items-center gap-6">
        <a href="{{ route('dashboard') }}" class="font-bold tracking-tight text-lg">VERA <span class="text-xs font-normal text-stone-500">prototipe</span></a>
        @auth
            <nav class="flex gap-4 text-sm text-stone-600">
                @if(auth()->user()->role === 'admin')
                    <a class="hover:text-stone-900" href="{{ route('admin.users.index') }}">Akun</a>
                @elseif(auth()->user()->role === 'dosen')
                    <a class="hover:text-stone-900" href="{{ route('dosen.assignments.index') }}">Tugas</a>
                @else
                    <a class="hover:text-stone-900" href="{{ route('mahasiswa.assignments.index') }}">Tugas</a>
                @endif
            </nav>
            <div class="ml-auto flex items-center gap-3 text-sm">
                <span class="text-stone-500">{{ auth()->user()->name }} · {{ auth()->user()->role }}</span>
                <form method="POST" action="{{ route('logout') }}">@csrf
                    <button class="px-3 py-1 rounded border border-stone-300 hover:bg-stone-100">Keluar</button>
                </form>
            </div>
        @endauth
    </div>
</header>
<main class="max-w-6xl mx-auto px-4 py-6">
    @if(session('status'))
        <div class="mb-4 rounded border border-emerald-300 bg-emerald-50 px-4 py-2 text-sm text-emerald-800">{{ session('status') }}</div>
    @endif
    @if($errors->any())
        <div class="mb-4 rounded border border-red-300 bg-red-50 px-4 py-2 text-sm text-red-800">
            <ul class="list-disc ml-4">@foreach($errors->all() as $e)<li>{{ $e }}</li>@endforeach</ul>
        </div>
    @endif
    @yield('content')
</main>
</body>
</html>
