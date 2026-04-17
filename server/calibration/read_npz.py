import numpy as np
data = np.load('calib.npz')
print("mtx:", data['camera_matrix'].flatten().tolist())
print("dist:", data['dist_coeffs'].flatten().tolist())