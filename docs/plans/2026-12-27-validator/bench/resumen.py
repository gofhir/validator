from pathlib import Path
from statistics import median
import csv,sys
w=csv.writer(sys.stdout)
w.writerow(['engine','case','p50_ms','p95_ms','p99_ms','min_p50_ms','max_p50_ms'])
for engine in ['go','hl7','hapi','firely']:
 for case in ['short','patient','leap']:
  rows=[]
  for i in range(1,4):
   lines=(Path('cross')/f'{engine}{i}.txt').read_text().splitlines()
   matching=[line.split() for line in lines if line.startswith('time '+case+' ')]
   if len(matching)!=1: sys.exit(f'Falta o se repite {case} en {engine}{i}')
   rows.append([int(x)/1e6 for x in matching[0][2:5]])
  times=[r[0] for r in rows]
  w.writerow([engine,case,*map(median,zip(*rows)),min(times),max(times)])
