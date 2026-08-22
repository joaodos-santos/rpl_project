#!/bin/bash
echo '#!/usr/bin/env python' > ../rpl.py
python -m zipfile -c rpl.zip ../__main__.py ../rpl && cat rpl.zip >> ../rpl.py && rm rpl.zip
