<svg viewBox="0 0 360 220" aria-hidden="true" xmlns="http://www.w3.org/2000/svg">
    @if ($slug === 'yanaka')
        <path fill="#f4c291" d="M0 0h360v220H0z"/>
        <circle fill="#da542e" cx="192" cy="79" r="49"/>
        <path fill="#587866" d="M0 67Q40 20 69 70Q85 56 112 97L175 164 268 77Q303 40 360 60V220H0"/>
        <path fill="#174b44" d="M0 85Q58 54 103 110L156 178H210L297 88Q340 50 360 98V220H0"/>
        <path fill="#ffdfa7" d="M164 145H207L292 220H65Z"/>
        @foreach ([0.45,0.72,1] as $scale)
            <g transform="translate(180 161) scale({{ $scale }})" fill="#ca4022">
                <path d="M-102 -115H-82L-86 42H-108ZM102 -115H82L86 42H108ZM-119 -94H119V-82H-119ZM-134 -131Q0 -112 134 -131L126 -114Q0 -101 -126 -114Z"/>
                <path fill="#162f30" d="M-144 -143Q0 -123 144 -143L136 -129Q0 -110 -136 -129Z"/>
                <path fill="#86331e" d="M-90 -110H-82L-86 42H-94ZM82 -110H90L94 42H86Z"/>
                <path fill="#263b38" d="M-107 12H-85V42H-108ZM107 12H85V42H108Z"/>
            </g>
        @endforeach
    @elseif ($slug === 'kanda')
        <path fill="#a9d3d2" d="M0 0h360v220H0z"/>
        <circle fill="#ffebad" cx="258" cy="54" r="34"/>
        <path fill="#668f89" d="M0 29H42V72H65V50H98V94H123V78H164V120H210V90H242V62H293V40H348V80H360V220H0"/>
        <path fill="#2d6867" d="M0 85H45V113H73V98H123V144H249V105H311V67H360V220H0"/>
        <path fill="#6fb7b7" d="M55 220L160 143H214L321 220Z"/>
        <path fill="#efce85" d="M165 172h52v3h-52zm22 13h36v3h-36zm-29 15h62v4h-62z"/>
        <g transform="rotate(-6 180 110)">
            @foreach ([25,127,229] as $x)
                <g transform="translate({{ $x }} 77)">
                    <rect width="100" height="35" rx="4" fill="#fff3d7"/>
                    <path fill="#d34622" d="M0 21H100V29H0Z"/>
                    <path fill="#15494b" d="M6 5h18v12H6zm23 0h18v12H29zm23 0h18v12H52zm23 0h18v12H75z"/>
                </g>
            @endforeach
            <path fill="#193f42" d="M-20 112H380V128H-20ZM12 123H81V240H12ZM275 123H336V240H275Z"/>
        </g>
        <path fill="#163630" d="M0 145L98 220H0ZM360 128L266 220H360Z"/>
    @else
        <path fill="#edb3a3" d="M0 0h360v220H0z"/>
        <circle fill="#fff1ca" cx="124" cy="84" r="49"/>
        <path fill="#525476" d="M233 155L248 59H242L240 48H248L251 7L254 48H262L260 59H254L269 155ZM0 87H39V108H84V123H151V98H176V131H216V101H239V150H270V98H324V74H360V220H0Z"/>
        <path fill="#447683" d="M0 148H360V220H0Z"/>
        <path fill="#f9c39a" d="M73 163H168V166H73ZM112 178H177V182H112ZM85 193H151V197H85ZM59 211H123V215H59Z"/>
        <path fill="#b44029" d="M0 127Q170 101 360 127V158Q285 116 194 148V161H159V148Q92 118 0 158Z"/>
        <path stroke="#793733" stroke-width="4" fill="none" d="M0 120Q170 94 360 120M0 129Q170 103 360 129"/>
    @endif
</svg>
