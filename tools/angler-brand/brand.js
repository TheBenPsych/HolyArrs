// Angler's logo files: node brand.js <static dir>
const fs=require('fs'),path=require('path');const {chromium}=require('playwright');const S=process.argv[2];
const M=(ink,dot)=>`<path d="M16 88C21 50 40 21 77 15" fill="none" stroke="${ink}" stroke-width="13" stroke-linecap="round"/><path d="M77 15V60" fill="none" stroke="${ink}" stroke-width="5.5"/><circle cx="77" cy="71" r="13" fill="${dot}"/>`;
const tile=(r,k=.62,bg='#25282c',ink='#f3f4f5',dot='#79aef8')=>`<svg xmlns="http://www.w3.org/2000/svg" width="1000" height="1000" viewBox="0 0 100 100"><rect width="100" height="100" rx="${r}" fill="${bg}"/><g transform="translate(${50-50*k} ${50-50*k}) scale(${k})">${M(ink,dot)}</g></svg>`;
const plain=(i,d)=>`<svg xmlns="http://www.w3.org/2000/svg" width="1000" height="1000" viewBox="0 0 100 100">${M(i,d)}</svg>`;
(async()=>{const b=path.join(S,'brand');const w=(f,c)=>fs.writeFileSync(path.join(b,f),c+'\n');
w('favicon.svg',tile(24,.7));w('mark-color.svg',tile(24));w('mark-color-on-dark.svg',tile(24));w('mark-plain-dark.svg',plain('#f3f4f5','#79aef8'));w('mark-plain-light.svg',plain('#1b1e22','#2160b8'));
const br=await chromium.launch();const p=await br.newPage();
const shot=async(svg,n)=>{await p.setViewportSize({width:n,height:n});await p.setContent(`<style>*{margin:0}svg{display:block;width:${n}px;height:${n}px}</style>${svg}`);return p.screenshot({omitBackground:true})};
for(const [f,svg,n] of [['harbor-icon-192.png',tile(24),192],['harbor-icon-512.png',tile(24),512],['harbor-icon-maskable-512.png',tile(0,.5),512],['apple-touch-icon-180.png',tile(0,.6),180]])fs.writeFileSync(path.join(b,f),await shot(svg,n));
const pics=[];for(const n of [16,32,48])pics.push([n,await shot(tile(n<32?20:24,.78),n)]);
const h=Buffer.alloc(6+16*pics.length);h.writeUInt16LE(0,0);h.writeUInt16LE(1,2);h.writeUInt16LE(pics.length,4);let o=h.length;pics.forEach(([n,d],i)=>{const e=6+16*i;h[e]=n;h[e+1]=n;h.writeUInt16LE(1,e+4);h.writeUInt16LE(32,e+6);h.writeUInt32LE(d.length,e+8);h.writeUInt32LE(o,e+12);o+=d.length});
fs.writeFileSync(path.join(S,'favicon.ico'),Buffer.concat([h,...pics.map(x=>x[1])]));await br.close()})();
