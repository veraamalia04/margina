<table class="text-sm border border-stone-200 bg-white">
    <thead><tr><th class="p-1.5 text-xs text-stone-500">acuan \ sistem</th>@foreach([0,1,2] as $j)<th class="p-1.5 w-14 text-center">{{ $j }}</th>@endforeach</tr></thead>
    <tbody>@foreach([0,1,2] as $i)<tr><th class="p-1.5 text-center">{{ $i }}</th>@foreach([0,1,2] as $j)
        <td class="p-1.5 text-center border border-stone-100 {{ $i === $j ? 'bg-emerald-50 font-semibold' : '' }}">{{ $matrix[$i][$j] }}</td>@endforeach</tr>@endforeach</tbody>
</table>
