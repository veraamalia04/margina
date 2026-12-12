@extends('layouts.app')
@section('title', 'Akun')
@section('content')
<div class="flex items-center mb-4"><h1 class="text-xl font-semibold">Akun pengguna</h1>
    <a href="{{ route('admin.users.create') }}" class="ml-auto rounded bg-stone-900 text-white text-sm px-3 py-1.5">Akun baru</a></div>
<table class="w-full bg-white border border-stone-200 rounded-lg text-sm">
    <thead class="text-left text-stone-500 border-b border-stone-200"><tr><th class="p-2">Nama</th><th class="p-2">Email</th><th class="p-2">Peran</th><th class="p-2">Kode partisipan</th><th class="p-2"></th></tr></thead>
    <tbody>
    @foreach($users as $u)
        <tr class="border-b border-stone-100">
            <td class="p-2">{{ $u->name }}</td><td class="p-2">{{ $u->email }}</td><td class="p-2">{{ $u->role }}</td>
            <td class="p-2 font-mono">{{ $u->participant?->code }}</td>
            <td class="p-2 text-right whitespace-nowrap">
                <a class="underline" href="{{ route('admin.users.edit', $u) }}">Ubah</a>
                <form class="inline" method="POST" action="{{ route('admin.users.destroy', $u) }}" onsubmit="return confirm('Hapus akun ini?')">@csrf @method('DELETE')
                    <button class="underline text-red-700 ml-2">Hapus</button></form>
            </td>
        </tr>
    @endforeach
    </tbody>
</table>
<div class="mt-3">{{ $users->links() }}</div>
@endsection
