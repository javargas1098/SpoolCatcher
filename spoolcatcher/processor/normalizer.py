import re


class Normalizer:
    def __init__(self):
        self.space_re = re.compile(r'\s+')
    
    def clean(self, text: str) -> str:
        lines = text.split('\n')
        cleaned_lines = []
        
        for line in lines:
            line = line.rstrip(' \t\r')
            line = self.space_re.sub(' ', line)
            cleaned_lines.append(line)
        
        return '\n'.join(cleaned_lines)