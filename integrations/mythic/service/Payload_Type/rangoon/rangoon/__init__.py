import glob
from importlib import import_module, invalidate_caches
from pathlib import Path

current_path = Path(__file__)
search_path = current_path.parent / "agent_functions" / "*.py"
invalidate_caches()

for module_path in glob.glob(f"{search_path}"):
    module_file = Path(module_path)
    if module_file.name == "__init__.py" or module_file.suffix != ".py":
        continue
    module = import_module(f"{__name__}.agent_functions.{module_file.stem}")
    for name in dir(module):
        if "__" not in name:
            globals()[name] = getattr(module, name)
